package shared

const (
	ENCRYPTION_KEY_LEN = 32
	FINGERPRINT_LEN    = 8
)

const (
	RADITHOR_CONFIG_PE_SECTION_NAME = ".xodata"

	RADITHOR_ENCRYPTION_KEYS_LEN = (ENCRYPTION_KEY_LEN * 2) // the len of the EncryptionKeys struct without the fingerprint
)

// generated with scripts/build-live
var (
	RADITHOR_ENCRYPTION_KEYS_FINGERPRINT = []byte{ // LIVE_BUILDER_MATCH:ENCRYPTION_KEYS_FINGERPRINT
		0xFF, 0x65, 0xB1, 0x58, // Fingerprint
		0xBF, 0xC5, 0xAF, 0x11, // Fingerprint
	}
)
