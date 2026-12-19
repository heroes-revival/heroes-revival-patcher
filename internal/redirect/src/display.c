// Corrects drawing errors of Android emulators on PCs.
//
// The game draws with OpenGL ES 1. Four things it does go wrong on
// emulators that run on PC processors (seen on LDPlayer):
//
//   1. A second texture that is turned on but has no picture must be ignored.
//      The emulator paints black instead, hiding maps and menus, and even
//      turning the texture off again does not help. Here the emulator is
//      not told about the second texture until it has a picture.
//   2. Letters are added to their picture piece by piece, and the pieces get
//      lost, so texts are missing. Here a copy of the picture is kept and
//      sent whole when it changed.
//   3. Asking whether something is turned on reads the wrong memory: it gives
//      wrong answers or ends the game. Here the answer comes from what the
//      game turned on and off itself.
//   4. Areas of one colour are drawn with no picture. The emulator paints them
//      with the last picture used instead: black bars with pieces of letters
//      around the scenes and behind messages. Here they get a white dot for a
//      picture, which leaves the colour as it is.
//
// On phones every call goes straight to the system.
typedef unsigned int u32;
typedef unsigned char u8;

extern void *dlopen(const char *name, int flags);
extern void *dlsym(void *lib, const char *name);
extern void *calloc(u32 n, u32 size);
extern void free(void *p);
extern void *memcpy(void *to, const void *from, u32 n);
extern int __system_property_get(const char *name, char *value);
extern int __android_log_write(int level, const char *tag, const char *text);

#define PUBLIC __attribute__((visibility("default")))
#define TEXTURE_2D 0x0DE1
#define TEXTURE0 0x84C0
#define ALPHA 0x1906
#define UNSIGNED_BYTE 0x1401
#define UNPACK_ALIGNMENT 0x0CF5

static struct {
	void (*ActiveTexture)(u32);
	void (*BindTexture)(u32, u32);
	void (*DeleteTextures)(int, const u32 *);
	void (*Disable)(u32);
	void (*DrawArrays)(u32, int, int);
	void (*Enable)(u32);
	void (*DisableClientState)(u32);
	void (*EnableClientState)(u32);
	u8 (*IsEnabled)(u32);
	void (*ClientActiveTexture)(u32);
	void (*GenTextures)(int, u32 *);
	void (*PixelStorei)(u32, int);
	void (*TexCoordPointer)(int, u32, int, const void *);
	void (*TexEnvf)(u32, u32, float);
	void (*TexEnvi)(u32, u32, int);
	void (*TexParameteri)(u32, u32, int);
	void (*TexImage2D)(u32, int, int, int, int, int, u32, u32, const void *);
	void (*TexSubImage2D)(u32, int, int, int, int, int, u32, u32, const void *);
} gl;

static int ready, fix;

#define UNITS 2
static u32 active, bound[UNITS], on[UNITS];
static int alignment = 4;
static int empty; // the second texture has no picture, so nothing is sent about it

#define COORDS 0x8078
static u32 client; // the unit texture coordinates are set for
// What the game turned on or off. Two things start turned on.
static struct { u32 what; int on; } states[48] = {{0x0BD0, 1}, {0x809D, 1}};

static u32 state_key(u32 what) {
	return what == TEXTURE_2D ? what | active << 16 : what == COORDS ? what | client << 16 : what;
}

static void turn(u32 what, int on) {
	u32 key = state_key(what);
	for (int i = 0; i < (int)(sizeof states / sizeof *states); i++) {
		if (states[i].what && states[i].what != key) continue;
		states[i].what = key;
		states[i].on = on;
		return;
	}
}

static int is_on(u32 key) {
	for (int i = 0; i < (int)(sizeof states / sizeof *states); i++)
		if (states[i].what == key) return states[i].on;
	return 0;
}

struct picture { u32 id; int w, h, changed; u8 *pixels; };
static struct picture pictures[16];
#define PICTURES (int)(sizeof pictures / sizeof *pictures)

static int on_pc(void) {
	static char v[92];
	__system_property_get("ro.product.cpu.abi", v);
	if (v[0] == 'x') return 1; // x86 or x86_64
	v[0] = 0;
	__system_property_get("ro.dalvik.vm.native.bridge", v);
	return v[0] && v[0] != '0';
}

static void start(void) {
	void *lib = dlopen("libGLESv1_CM.so", 2);
#define FIND(name) *(void **)&gl.name = dlsym(lib, "gl" #name)
	FIND(ActiveTexture); FIND(BindTexture); FIND(DeleteTextures); FIND(Disable); FIND(DrawArrays);
	FIND(Enable); FIND(GenTextures); FIND(PixelStorei); FIND(TexImage2D); FIND(TexCoordPointer); FIND(TexEnvf); FIND(TexEnvi); FIND(TexParameteri); FIND(TexSubImage2D);
	FIND(DisableClientState); FIND(EnableClientState); FIND(IsEnabled); FIND(ClientActiveTexture);
	fix = empty = on_pc();
	ready = 1;
	if (fix) __android_log_write(4, "heroes-revival", "emulator drawing corrections on");
}
#define START if (!ready) start()

static struct picture *find(u32 id) {
	for (int i = 0; id && i < PICTURES; i++)
		if (pictures[i].id == id) return &pictures[i];
	return 0;
}

static u32 dot;

// Puts the white dot in the first texture. It is sent every time: the system
// may have lost it while the app was in the background.
static void use_dot(void) {
	static const u8 white[4] = {255, 255, 255, 255};
	if (!dot) gl.GenTextures(1, &dot);
	gl.BindTexture(TEXTURE_2D, dot);
	gl.TexParameteri(TEXTURE_2D, 0x2801, 0x2600); // smaller: nearest
	gl.TexParameteri(TEXTURE_2D, 0x2800, 0x2600); // larger: nearest
	gl.TexImage2D(TEXTURE_2D, 0, 0x1908, 1, 1, 0, 0x1908, UNSIGNED_BYTE, white); // RGBA
}

static void forget(u32 id) {
	struct picture *p = find(id);
	if (!p) return;
	free(p->pixels);
	p->pixels = 0;
	p->id = 0;
}

// Copies a block of 8 bit pixels into the kept picture.
static void put(struct picture *p, int x, int y, int w, int h, const u8 *from) {
	int row = (w + alignment - 1) & ~(alignment - 1);
	for (int i = 0; i < h; i++)
		memcpy(p->pixels + (y + i) * p->w + x, from + i * row, w);
}

PUBLIC void glActiveTexture(u32 unit) {
	START;
	active = unit - TEXTURE0;
	if (!(empty && active == 1)) gl.ActiveTexture(unit);
}

PUBLIC void glBindTexture(u32 target, u32 id) {
	START;
	if (target == TEXTURE_2D && active < UNITS) bound[active] = id;
	if (fix && target == TEXTURE_2D && active == 1) {
		if (!id && empty) return;
		if (!id) { // from now on it is empty
			gl.BindTexture(target, 0);
			gl.Disable(TEXTURE_2D);
			gl.ClientActiveTexture(TEXTURE0 + 1);
			gl.DisableClientState(COORDS);
			gl.ClientActiveTexture(TEXTURE0);
			gl.ActiveTexture(TEXTURE0);
			empty = 1;
			return;
		}
		if (empty) {
			empty = 0;
			gl.ActiveTexture(TEXTURE0 + 1);
			if (on[1]) gl.Enable(TEXTURE_2D);
			if (client == 1) gl.ClientActiveTexture(TEXTURE0 + 1);
		}
	}
	gl.BindTexture(target, id);
}

PUBLIC void glEnable(u32 what) {
	START;
	if (what == TEXTURE_2D && active < UNITS) on[active] = 1;
	turn(what, 1);
	if (!(empty && active == 1 && what == TEXTURE_2D)) gl.Enable(what);
}

PUBLIC void glDisable(u32 what) {
	START;
	if (what == TEXTURE_2D && active < UNITS) on[active] = 0;
	turn(what, 0);
	if (!(empty && active == 1 && what == TEXTURE_2D)) gl.Disable(what);
}

PUBLIC void glClientActiveTexture(u32 unit) {
	START;
	client = unit - TEXTURE0;
	if (!(empty && client == 1)) gl.ClientActiveTexture(unit);
}

PUBLIC void glEnableClientState(u32 what) {
	START;
	turn(what, 1);
	if (!(empty && client == 1 && what == COORDS)) gl.EnableClientState(what);
}

PUBLIC void glDisableClientState(u32 what) {
	START;
	turn(what, 0);
	if (!(empty && client == 1 && what == COORDS)) gl.DisableClientState(what);
}

PUBLIC void glTexCoordPointer(int n, u32 type, int step, const void *at) {
	START;
	if (!(empty && client == 1)) gl.TexCoordPointer(n, type, step, at);
}

PUBLIC void glTexEnvi(u32 target, u32 what, int value) {
	START;
	if (!(empty && active == 1)) gl.TexEnvi(target, what, value);
}

PUBLIC void glTexEnvf(u32 target, u32 what, float value) {
	START;
	if (!(empty && active == 1)) gl.TexEnvf(target, what, value);
}

PUBLIC u8 glIsEnabled(u32 what) {
	START;
	if (!fix) return gl.IsEnabled(what);
	return is_on(state_key(what));
}

PUBLIC void glPixelStorei(u32 what, int value) {
	START;
	if (what == UNPACK_ALIGNMENT && (value == 1 || value == 2 || value == 4 || value == 8)) alignment = value;
	gl.PixelStorei(what, value);
}

// New numbers may be old ones again, for example after the app was in the
// background and lost its pictures.
PUBLIC void glGenTextures(int n, u32 *ids) {
	START;
	gl.GenTextures(n, ids);
	for (int i = 0; fix && i < n; i++) {
		forget(ids[i]);
		if (ids[i] == dot) dot = 0;
	}
}

PUBLIC void glDeleteTextures(int n, const u32 *ids) {
	START;
	for (int i = 0; i < n; i++) {
		if (fix) forget(ids[i]);
		for (int u = 0; u < UNITS; u++)
			if (bound[u] == ids[i]) bound[u] = 0;
	}
	gl.DeleteTextures(n, ids);
}

PUBLIC void glTexImage2D(u32 target, int level, int inner, int w, int h, int border, u32 format, u32 type, const void *pixels) {
	START;
	gl.TexImage2D(target, level, inner, w, h, border, format, type, pixels);
	if (!fix || target != TEXTURE_2D || level != 0 || active >= UNITS || !bound[active]) return;
	forget(bound[active]);
	if (format != ALPHA || type != UNSIGNED_BYTE || w <= 0 || h <= 0 || w > 2048 || h > 2048) return;
	for (int i = 0; i < PICTURES; i++) {
		struct picture *p = &pictures[i];
		if (p->id) continue;
		p->pixels = calloc(w, h);
		if (!p->pixels) return;
		p->id = bound[active];
		p->w = w;
		p->h = h;
		p->changed = 0;
		if (pixels) put(p, 0, 0, w, h, pixels);
		return;
	}
}

PUBLIC void glTexSubImage2D(u32 target, int level, int x, int y, int w, int h, u32 format, u32 type, const void *pixels) {
	START;
	struct picture *p = fix && target == TEXTURE_2D && level == 0 && active < UNITS ? find(bound[active]) : 0;
	if (p && pixels && format == ALPHA && type == UNSIGNED_BYTE && x >= 0 && y >= 0 && w >= 0 && h >= 0 && x <= p->w - w && y <= p->h - h) {
		put(p, x, y, w, h, pixels);
		p->changed = 1;
		return;
	}
	gl.TexSubImage2D(target, level, x, y, w, h, format, type, pixels);
}

PUBLIC void glDrawArrays(u32 mode, int first, int count) {
	START;
	// The second texture is never one of the pictures kept for letters.
	struct picture *p = fix && on[0] ? find(bound[0]) : 0;
	if (p && p->changed) {
		u32 real = empty && active == 1 ? 0 : active;
		if (real) gl.ActiveTexture(TEXTURE0);
		gl.PixelStorei(UNPACK_ALIGNMENT, 1);
		gl.TexImage2D(TEXTURE_2D, 0, ALPHA, p->w, p->h, 0, ALPHA, UNSIGNED_BYTE, p->pixels);
		gl.PixelStorei(UNPACK_ALIGNMENT, alignment);
		if (real) gl.ActiveTexture(TEXTURE0 + real);
		p->changed = 0;
	}
	if (!fix || (on[0] && bound[0])) {
		gl.DrawArrays(mode, first, count);
		return;
	}
	u32 real = empty && active == 1 ? 0 : active;
	if (real) gl.ActiveTexture(TEXTURE0);
	use_dot();
	gl.DrawArrays(mode, first, count);
	gl.BindTexture(TEXTURE_2D, bound[0]);
	if (real) gl.ActiveTexture(TEXTURE0 + real);
}
