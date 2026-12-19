// Sends the game's calls to the player's own server.
//
// The game looks its server up by name with getaddrinfo. This library takes
// the file name of one of the libraries the game loads (and loads that one
// itself, under its new name), so its getaddrinfo is found before the
// system's. It answers with the player's computer for that one name; every
// other name goes to the system unchanged.
//
// build.sh turns this file into ../redirect.bin.
typedef unsigned int size;
extern void *dlopen(const char *name, int flags);
extern void *dlsym(void *lib, const char *name);

struct slot { char mark[16]; char name[64]; char host[64]; char port[8]; char own[8]; };
// The patcher fills this in.
__attribute__((used, visibility("hidden"))) volatile const struct slot server = {"HEROES-REVIVAL:", "", "", "", ""};

extern void own_server(const volatile char *port);

typedef int (*lookup)(const char *, const char *, const void *, void **);

static int same(const char *a, const volatile char *b) {
	while (*a && *a == *b) a++, b++;
	return *a == *b;
}

__attribute__((visibility("default")))
int getaddrinfo(const char *node, const char *service, const void *hints, void **result) {
	static lookup next;
	if (!next) {
		void *libc = dlopen("libc.so", 2);
		next = libc ? (lookup)dlsym(libc, "getaddrinfo") : 0;
		if (!next) return 4; // EAI_FAIL
	}
	if (node && server.name[0] && same(node, server.name)) {
		if (server.own[0]) own_server(server.port);
		return next((const char *)server.host, (const char *)server.port, hints, result);
	}
	return next(node, service, hints, result);
}
