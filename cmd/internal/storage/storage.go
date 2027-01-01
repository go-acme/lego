package storage

import (
	"encoding/json"
	"os"
)

type Storage struct {
	Certificate   *CertificatesStorage
	Account       *AccountsStorage
	Archiver      *Archiver
	Configuration *ConfigurationStorage
}

func New(basePath string) *Storage {
	return &Storage{
		Certificate:   NewCertificatesStorage(basePath),
		Account:       NewAccountsStorage(basePath),
		Archiver:      NewArchiver(basePath),
		Configuration: NewConfigurationStorage(basePath),
	}
}

func ReadJSONFile[T any](filename string) (*T, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	result := new(T)

	err = json.Unmarshal(data, result)
	if err != nil {
		return nil, err
	}

	return result, nil
}
