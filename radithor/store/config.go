package store

const ( // LIVE_BUILDER_CONFIG_IDS
	// bot
	BOT_TOKEN      uint8 = 1
	SERVER_ID      uint8 = 2
	CATEGORY_ID    uint8 = 3
	COMMAND_PREFIX uint8 = 4
	TRACKING_ID    uint8 = 5

	// setup
	REQUIRE_ADMIN                uint8 = 15
	PROMPT_ADMIN                 uint8 = 16
	FORCE_ADMIN                  uint8 = 17
	CONTINUE_WITHOUT_ADMIN       uint8 = 18
	USE_CUSTOM_DIRECTORY         uint8 = 6
	CUSTOM_DIRECTORY_PATH        uint8 = 7
	RANDOMIZE_DIRECTORY          uint8 = 8
	USE_CUSTOM_NAME              uint8 = 9
	CUSTOM_NAME                  uint8 = 10
	RANDOMIZE_NAME               uint8 = 11
	USE_ALTERNATE_DATA_STREAM    uint8 = 12
	CUSTOM_ALTERNATE_DATA_STREAM uint8 = 13
	HIDE_RADITHOR_FILE           uint8 = 14

	// options
	PERIODIC_RELOCATION          uint8 = 19 // todo
	RELOCATION_INTERVAL          uint8 = 20 // todo
	RELOCATE_ON_DISCOVERY        uint8 = 21 // todo
	CONSTANT_IMPERSONATION       uint8 = 22 // todo
	INSTANT_PANIC_MODE           uint8 = 23
	PROTECT_RADITHOR_FILE        uint8 = 38
	RANDOMIZE_NAME_ON_RELOCATION uint8 = 39

	// persistence
	PERSISTENCE_NAME                      uint8 = 24
	RANDOMIZE_PERSISTENCE_NAMES           uint8 = 37
	CLONE_PERSISTENCE_FILE_LOCATION       uint8 = 25 // todo
	ENSURE_DIFFERENT_PERSISTENCE_LOCATION uint8 = 26 // todo
	TASK_SCHEDULER                        uint8 = 27
	REGISTRY                              uint8 = 28
	STARTUP_FOLDER                        uint8 = 29
	TASK_SCHEDULER_NAME                   uint8 = 34
	REGISTRY_NAME                         uint8 = 35
	STARTUP_FOLDER_NAME                   uint8 = 36

	// advanced
	WHITELISTED_OPERATOR_IDS          uint8 = 30
	AGGRESSIVE_LAUNCH_CHECKS          uint8 = 31
	INVOLVE_FINGERPRINT_IN_ENCRYPTION uint8 = 32 // todo

	// builder generated
	MUTEX_NAME uint8 = 33
)
