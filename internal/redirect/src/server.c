// Starts the game server that is inside the app, for playing without a
// computer. The server is a program of its own, kept with the app's libraries
// (the only place Android allows an app to run programs from).
typedef unsigned int u32;
extern int open(const char *name, int flags, ...);
extern int read(int f, void *to, u32 n);
extern int close(int f);
extern int dup2(int from, int to);
extern int mkdir(const char *name, u32 mode);
extern int fork(void);
extern int execve(const char *name, char *const *args, char *const *env);
extern void _exit(int code);
extern int socket(int family, int type, int protocol);
extern int connect(int s, const void *to, u32 size);
extern int usleep(u32 us);
extern int waitpid(int pid, int *status, int flags);
extern int __system_property_get(const char *name, char *value);
extern int __android_log_write(int level, const char *tag, const char *text);

static int add(char *to, int at, int size, const char *text) {
	while (*text && at < size - 1) to[at++] = *text++;
	to[at] = 0;
	return at;
}

static int answers(int port) {
	struct { unsigned short family, port; u32 address; char rest[8]; } to = {2, (unsigned short)(port >> 8 | port << 8), 0x0100007f, {0}};
	int s = socket(2, 1, 0);
	if (s < 0) return 0;
	int ok = connect(s, &to, sizeof to) == 0;
	close(s);
	return ok;
}

// The folder of the app's libraries, found from this library's own place.
static int library_folder(char *out, int size) {
	static char part[4096], line[512];
	int f = open("/proc/self/maps", 0), n, at = 0;
	if (f < 0) return 0;
	while ((n = read(f, part, sizeof part)) > 0)
		for (int i = 0; i < n; i++) {
			if (part[i] != '\n') {
				if (at < (int)sizeof line - 1) line[at++] = part[i];
				continue;
			}
			line[at] = 0;
			static const char name[] = "/libNwIAP.so";
			int from = 0, len = sizeof name - 1, same = at > len;
			for (int k = 0; same && k < len; k++) same = line[at - len + k] == name[k];
			while (line[from] && line[from] != '/') from++;
			if (same && from < at - len && at - len - from < size) {
				line[at - len] = 0;
				add(out, 0, size, line + from);
				close(f);
				return 1;
			}
			at = 0;
		}
	close(f);
	return 0;
}

static int start(void) {
	static char lib[400], program[440], pc[440], app[440], home[300], log[330];
	static char e_home[330], e_home2[330], e_tmp[330], e_app[460], e_data[460], e_zone[128], zone[92], package[200];
	int f = open("/proc/self/cmdline", 0), n = f < 0 ? 0 : read(f, package, sizeof package - 1);
	if (f >= 0) close(f);
	if (n <= 0 || !library_folder(lib, sizeof lib)) return 0;
	for (int i = 0; package[i]; i++) if (package[i] == ':') package[i] = 0;
	add(program, add(program, 0, sizeof program, lib), sizeof program, "/libheroes.so");
	add(pc, add(pc, 0, sizeof pc, lib), sizeof pc, "/libheroes86.so");
	n = add(app, 0, sizeof app, lib);
	for (int up = 0; up < 2; up++) while (n > 0 && app[--n] != '/') {} // .../lib/arm
	add(app, n, sizeof app, "/base.apk");
	n = add(home, add(home, 0, sizeof home, "/data/data/"), sizeof home, package);
	n = add(home, n, sizeof home, "/files");
	mkdir(home, 0700);
	add(home, n, sizeof home, "/server");
	mkdir(home, 0700);
	add(log, add(log, 0, sizeof log, home), sizeof log, "/server.txt");
	__system_property_get("persist.sys.timezone", zone);
#define ENV(to, name, value) add(to, add(to, 0, sizeof to, name "="), sizeof to, value)
	ENV(e_home, "REVIVAL_HOME", home); ENV(e_home2, "HOME", home); ENV(e_tmp, "TMPDIR", home);
	ENV(e_app, "REVIVAL_APP", app); ENV(e_data, "REVIVAL_DATA", app); ENV(e_zone, "TZ", zone);
	char *env[] = {e_home, e_home2, e_tmp, e_app, e_data, e_zone, 0};
	int pid = fork();
	if (pid) return pid > 0 ? pid : 0;
	int none = open("/dev/null", 0), out = open(log, 01 | 0100 | 01000, 0600);
	dup2(none, 0); dup2(out, 1); dup2(out, 2);
	for (int i = 3; i < 1024; i++) close(i);
	// The one for PC processors first: a phone refuses it at once, while an
	// emulator accepts the other one and then fails to run it.
	char *args[] = {pc, 0};
	execve(pc, args, env);
	args[0] = program;
	execve(program, args, env);
	_exit(127);
	return 0;
}

// Makes sure the server runs. Called before every lookup of its name, so it
// also comes back if the system ended it.
__attribute__((visibility("hidden"))) void own_server(const volatile char *digits) {
	static volatile int busy;
	int port = 0, pid;
	while (*digits >= '0' && *digits <= '9') port = port * 10 + *digits++ - '0';
	while (__sync_lock_test_and_set(&busy, 1)) usleep(20000);
	if (!answers(port) && (pid = start())) {
		int i = 0, status;
		while (i < 600 && !answers(port)) {
			if (waitpid(pid, &status, 1) == pid) { i = 600; break; }
			usleep(50000);
			i++;
		}
		__android_log_write(i < 600 ? 4 : 6, "heroes-revival", i < 600 ? "game server started" : "the game server did not start; see server.txt");
	}
	__sync_lock_release(&busy);
}
