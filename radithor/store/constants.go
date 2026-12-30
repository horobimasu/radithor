package store

const (
	// if this is false, none of the other
	// vals in this block will matter
	DEBUG_MODE_ENABLED = false

	// if this is true, only the owner of the server
	// will be able to run any commands
	DEBUG_MODE_ONLY_LET_OWNER_RUN_COMMANDS = true

	// overrides the value of state.DeviceFingerprint to "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	// and therfore overrides the results of core_funcs.GenerateFingerprint()
	//
	// this will also return zeroed values for core_funcs.GetUnhashedFingerprint()
	DEBUG_MODE_HIDE_FINGERPRINT = true

	// the logs will also be written to this file after it is written to the main
	// logs file
	DEBUG_MODE_LOG_FILE_PROXY_TO_PATH = "~\\Desktop\\rad_debug_logs.txt"

	// the name of the mutex file when in debug mode
	// if it is empty, it will defalt to the default one in the config
	DEBUG_MODE_MUTEX_FILE_NAME = "radithor mutex.tmp"

	// when the bot fails authentication, instead of just wiping,
	// it will prompt a message box and only when Yes is cliked will
	// it wipe itself
	DEBUG_MODE_PROMPT_MSGBOX_TO_EXIT_WHEN_BOT_AUTH_FAIL = true
)

const (
	DISALLOW_LOGGING = false

	SHORTEN_USERPROFILE_PATHS_IN_LOGS = true

	SALT_FINGERPRINT_HASH_WITH_VERSION_UPDATE = false
)

const (
	VERSION_UPDATE = 19
	VERSION_PATCH  = 4
)
