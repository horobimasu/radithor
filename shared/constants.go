package shared

const (
	ENCRYPTION_KEY_LEN = 32
	FINGERPRINT_LEN    = 8
)

const (
	RADITHOR_CONFIG_PE_SECTION_NAME = ".rodata"

	RADITHOR_ENCRYPTION_KEYS_LEN = (ENCRYPTION_KEY_LEN * 2) // the len of the EncryptionKeys struct without the fingerprint
)

// generated with scripts/build-live
var (
	RADITHOR_ENCRYPTION_KEYS_FINGERPRINT = []byte{ // LIVE_BUILDER_MATCH:ENCRYPTION_KEYS_FINGERPRINT
		0x95, 0x04, 0x40, 0x67, // Fingerprint
		0xC5, 0x38, 0x49, 0xE3, // Fingerprint
	}
)
