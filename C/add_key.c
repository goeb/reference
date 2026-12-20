/*
 * This illustrates how a key can be added into a session keyring
 * and be read by child processes, but not by the parent.
 *
 * Compile:
 *   gcc -o add_key add_key.c -lkeyutils
 *
 * Execute:
 *   ./add_key
 *   key_serial_number=597027238
 *   exe: keyctl print 597027238
 *   0000
 *
 * Do the same in the parent shell (terminal):
 * keyctl print 597027238
 * keyctl_read_alloc: Required key not available
 */
#include <keyutils.h>
#include <stdio.h>
#include <stdlib.h>

int main() {

	// Change the session keyring to a new anonymous keyring
	// so that other process that share the same session keyring cannot access to it.
	key_serial_t ks_sessionkeyring = keyctl_join_session_keyring(NULL);
	if (ks_sessionkeyring == -1) {
		perror("cannot keyctl_join_session_keyring");
		return 1;
	}

	key_serial_t key_serial_number = add_key("user", "reenc:ks0", "0000", 4, KEY_SPEC_SESSION_KEYRING);
	if (key_serial_number == -1) {
		perror("cannot add_key");
		return 1;
	}
	printf("key_serial_number=%d\n", key_serial_number);

	char buffer[1024];
	sprintf(buffer, "keyctl print %d", key_serial_number);
	printf("exe: %s\n", buffer);
	system(buffer);
	return 0;
}
