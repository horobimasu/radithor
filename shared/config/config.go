package config

import (
	"errors"
	"shared"

	"github.com/horobimasu/gotils"
)

var (
	ErrNoConfig         = errors.New("config does not exist")
	ErrConfigAlreadySet = errors.New("config already set")
)

var (
	loadedConfigData          = []byte{}
	loadedConfigEncryptionKey = []byte{}
)

var configSet bool

func RegisterConfig(rawConfig []byte) error {
	if configSet {
		return ErrConfigAlreadySet
	}

	var err error

	loadedConfigEncryptionKey, err = gotils.GenRandomBytes(shared.ENCRYPTION_KEY_LEN)
	if err != nil {
		return err
	}

	loadedConfigData, err = gotils.EncryptAesGcm(rawConfig, loadedConfigEncryptionKey)
	if err != nil {
		return err
	}

	defer clear(rawConfig)

	configSet = true
	return nil
}

// we are just gonna assume that it is set

func GetConfigAny[T any](id uint8) T {
	var thing T

	config, err := gotils.DecryptAesGcm(loadedConfigData, loadedConfigEncryptionKey)
	if err != nil {
		return thing
	}

	data, found := GetConfigRaw(config, id)
	if !found {
		return thing
	}

	defer clear(config)

	value, _ := data.(T)
	return value
}

func GetConfigString(id uint8) string {
	config, err := gotils.DecryptAesGcm(loadedConfigData, loadedConfigEncryptionKey)
	if err != nil {
		return ""
	}

	data, found := GetConfigRaw(config, id)
	if !found {
		return ""
	}

	defer clear(config)

	bytes, correct := data.([]byte)
	if !correct {
		return ""
	}

	return string(bytes)
}
