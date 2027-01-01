package storage

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-acme/lego/v5/cmd/internal/configuration"
	"github.com/go-acme/lego/v5/log"
	"github.com/mattn/go-zglob"
)

func (m *Archiver) Certificates(certificates map[string]*configuration.Certificate) error {
	err := m.cleanArchivedCertificates(m.maxTimeBeforeCleaning)
	if err != nil {
		return fmt.Errorf("clean archived certificates: %w", err)
	}

	err = m.archiveRemovedCertificates(certificates)
	if err != nil {
		return fmt.Errorf("archive removed certificates: %w", err)
	}

	return nil
}

func (m *Archiver) Certificate(certID string) error {
	return m.archiveCertificates(func(resourceID string) bool {
		return certID != resourceID
	}, false)
}

func (m *Archiver) ListArchivedCertificates() ([]string, error) {
	return listArchives(m.certificatesArchivePath)
}

func (m *Archiver) archiveRemovedCertificates(certificates map[string]*configuration.Certificate) error {
	// Only archive the certificates that are not in the configuration.
	return m.archiveCertificates(func(resourceID string) bool {
		_, ok := certificates[resourceID]

		return ok
	}, true)
}

func (m *Archiver) archiveCertificates(skip func(resourceID string) bool, managedOnly bool) error {
	_, err := os.Stat(m.certificatesBasePath)
	if os.IsNotExist(err) {
		return nil
	}

	matches, err := zglob.Glob(filepath.Join(m.certificatesBasePath, "*.json"))
	if err != nil {
		return fmt.Errorf("search certificate files: %w", err)
	}

	date := strconv.FormatInt(time.Now().Unix(), 10)

	for _, filename := range matches {
		resource, err := ReadJSONFile[Certificate](filename)
		if err != nil {
			return fmt.Errorf("reading certificate file %q: %w", filename, err)
		}

		if skip(resource.ID) {
			continue
		}

		// If managedOnly is true, only archive managed certificates (aka created from the configuration file or migrated).
		if managedOnly && !isManaged(resource.Origin) {
			log.Info("The certificate has been created by the command line and not defined in the configuration: skipping the archive.",
				log.CertNameAttr(resource.ID))

			continue
		}

		err = m.archiveOneCertificate(filename, date, resource)
		if err != nil {
			return fmt.Errorf("archive certificate %q: %w", resource.ID, err)
		}
	}

	return nil
}

func (m *Archiver) archiveOneCertificate(filename, date string, resource *Certificate) error {
	dest := filepath.Join(m.certificatesArchivePath, strings.TrimSuffix(filepath.Base(filename), filepath.Ext(filename))+"_"+date+".zip")

	log.Info("Archiving certificate", log.CertNameAttr(resource.ID), slog.String("archive", dest))

	err := CreateNonExistingFolder(filepath.Dir(dest))
	if err != nil {
		return fmt.Errorf("could not check/create the certificates archive folder %q: %w", filepath.Dir(dest), err)
	}

	files, err := getCertificateFiles(filename, resource.ID)
	if err != nil {
		return err
	}

	rel, err := filepath.Rel(m.basePath, filepath.Dir(filename))
	if err != nil {
		return err
	}

	err = compressFiles(dest, files, rel)
	if err != nil {
		return fmt.Errorf("compress certificate files: %w", err)
	}

	for _, file := range files {
		err = os.Remove(file)
		if err != nil {
			return fmt.Errorf("remove certificate file %q: %w", file, err)
		}
	}

	return nil
}

func (m *Archiver) cleanArchivedCertificates(maxTimeBeforeCleaning time.Duration) error {
	_, err := os.Stat(m.certificatesArchivePath)
	if os.IsNotExist(err) {
		return nil
	}

	return cleanArchives(filepath.Join(m.certificatesArchivePath, "*.zip"), maxTimeBeforeCleaning)
}

func getCertificateFiles(filename, resourceID string) ([]string, error) {
	files, err := filepath.Glob(filepath.Join(filepath.Dir(filename), SanitizedName(resourceID)+".*"))
	if err != nil {
		return nil, err
	}

	var restrictedFiles []string

	baseFilename := filepath.Join(filepath.Dir(filename), SanitizedName(resourceID))

	// Filter files to avoid ambiguous names (ex: foo.com and foo.com.uk)
	for _, file := range files {
		if strings.TrimSuffix(file, filepath.Ext(file)) != baseFilename && file != baseFilename+ExtIssuer {
			continue
		}

		restrictedFiles = append(restrictedFiles, file)
	}

	return restrictedFiles, nil
}
