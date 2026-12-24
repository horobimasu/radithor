package config

import (
	"bytes"
	"crypto/sha256"
	"debug/pe"
	"encoding/binary"
	"errors"
	"io"
	"os"

	"github.com/horobimasu/gotils"
)

func GetAndDecryptConfig(
	execFilePath string,
	sectionName string,
	encryptionKey []byte,
) ([]byte, []byte, error) { // hash of raw config, decrypted config, err
	data, err := readSectionDirect(execFilePath, sectionName)
	if err != nil {
		file, err := pe.Open(execFilePath)
		if err != nil {
			return nil, nil, err
		}

		defer file.Close()

		section := file.Section(sectionName)
		if section == nil {
			return nil, nil, ErrNoConfig
		}

		data, err = section.Data()
		if err != nil {
			return nil, nil, err
		}

		if int(section.VirtualSize) < len(data) {
			data = data[:section.VirtualSize]
		}
	}

	rawConfigHash := sha256.Sum256(data)
	decryptedConfig, err := gotils.DecryptAesGcm(data, encryptionKey)

	return rawConfigHash[:], decryptedConfig, err
}

func readSectionDirect(execFilePath string, sectionName string) ([]byte, error) {
	file, err := os.Open(execFilePath)
	if err != nil {
		return nil, err
	}

	defer file.Close()

	var peOffset uint32

	err = binary.Read(io.NewSectionReader(file, 0x3C, 4), binary.LittleEndian, &peOffset)
	if err != nil {
		return nil, err
	}

	reader := io.NewSectionReader(file, int64(peOffset)+4, 1<<62)

	var fileHeader pe.FileHeader

	err = binary.Read(reader, binary.LittleEndian, &fileHeader)
	if err != nil {
		return nil, err
	}

	_, err = reader.Seek(int64(fileHeader.SizeOfOptionalHeader), io.SeekCurrent)
	if err != nil {
		return nil, err
	}

	for range fileHeader.NumberOfSections {
		var sectionHeader pe.SectionHeader32

		err = binary.Read(reader, binary.LittleEndian, &sectionHeader)
		if err != nil {
			return nil, err
		}

		if string(bytes.TrimRight(sectionHeader.Name[:], "\x00")) != sectionName {
			continue
		}

		data := make([]byte, min(sectionHeader.VirtualSize, sectionHeader.SizeOfRawData))

		_, err := io.ReadFull(
			io.NewSectionReader(file, int64(sectionHeader.PointerToRawData), int64(len(data))),
			data,
		)

		return data, err
	}

	return nil, errors.New("failed to find section")
}
