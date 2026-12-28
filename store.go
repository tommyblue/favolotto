package favolotto

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Store struct {
	inNfc     <-chan string
	inFname   chan<- string
	storePath string
	data      []Metadata
	lastNfc   string
	reads     tagLog

	mu sync.Mutex
}

type Metadata struct {
	NfcTag string `json:"nfc_tag"`
	Name   string `json:"name"`
}

func NewStore(storePath string, inNfc <-chan string, inFname chan<- string) (*Store, error) {
	store := &Store{
		inNfc:     inNfc,
		inFname:   inFname,
		storePath: storePath,
	}

	if _, err := os.Stat(store.metadataPath()); err != nil {
		log.Printf("metadata file not found, creating new one")
		store.storeMetadata([]Metadata{})
	}

	store.refreshMetadata()

	return store, nil
}

func (s *Store) Run(ctx context.Context) {
	resetTime := 5 * time.Second
	resetTicker := time.NewTicker(resetTime)
	defer resetTicker.Stop()
	for {
		select {
		case <-ctx.Done():
			log.Printf("store context done")
			return
		case <-resetTicker.C:
			if s.lastNfc != "" {
				log.Printf("resetting last NFC tag")
				s.lastNfc = ""
			}
		case nfc := <-s.inNfc:
			resetTicker.Reset(resetTime)
			if s.lastNfc == nfc {
				continue
			}
			s.lastNfc = nfc
			s.reads.add(nfc, time.Now())
			if path, ok := s.SongPath(nfc); ok {
				log.Printf("NFC tag %s found, playing %s", nfc, filepath.Base(path))
				s.inFname <- path
			} else {
				log.Printf("NFC tag %s has no song", nfc)
			}
		}
	}
}

func (s *Store) LastNfc() string {
	return s.lastNfc
}

// SongPath returns the file of the song associated to nfcTag.
func (s *Store) SongPath(nfcTag string) (string, bool) {
	idx := s.findTag(nfcTag)
	if idx == -1 {
		return "", false
	}
	return filepath.Join(s.storePath, s.data[idx].Name), true
}

// TagReads returns the last NFC reads, newest first, with the song
// currently associated to each tag.
func (s *Store) TagReads() []TagRead {
	reads := s.reads.list()
	for i := range reads {
		if idx := s.findTag(reads[i].NfcTag); idx != -1 {
			reads[i].Song = s.data[idx].Name
		}
	}
	return reads
}

func (s *Store) putSong(nfcTag, fname string, file multipart.File) error {
	filePath := filepath.Join(s.storePath, fname)
	outFile, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("error creating file: %w", err)
	}
	defer outFile.Close()

	_, err = io.Copy(outFile, file)
	if err != nil {
		return fmt.Errorf("error copying file: %w", err)
	}

	// replace the song already associated to nfcTag, if any
	meta := s.data
	if idx := s.findTag(nfcTag); idx != -1 {
		if meta[idx].Name != fname {
			if err := s.removeFile(meta[idx].Name); err != nil {
				return err
			}
		}
		meta[idx].Name = fname
	} else {
		meta = append(meta, Metadata{NfcTag: nfcTag, Name: fname})
	}

	return s.storeMetadata(meta)
}

func (s *Store) deleteSong(nfcTag string) error {
	idx := s.findTag(nfcTag)
	if idx == -1 {
		return fmt.Errorf("nfcTag not found")
	}

	meta := s.data
	if err := s.removeFile(meta[idx].Name); err != nil {
		return err
	}

	return s.storeMetadata(append(meta[:idx], meta[idx+1:]...))
}

// findTag returns the index of nfcTag in the metadata, or -1.
func (s *Store) findTag(nfcTag string) int {
	for idx, m := range s.data {
		if m.NfcTag == nfcTag {
			return idx
		}
	}
	return -1
}

func (s *Store) removeFile(name string) error {
	if err := os.Remove(filepath.Join(s.storePath, name)); err != nil {
		return fmt.Errorf("error removing file %s: %w", name, err)
	}
	return nil
}

func (s *Store) getMetadata() []Metadata {
	return s.data
}

func (s *Store) metadataPath() string {
	return filepath.Join(s.storePath, "metadata.json")
}

// storeMetadata atomically writes data to metadata.json and reloads it.
func (s *Store) storeMetadata(data []Metadata) error {
	if err := s.writeMetadata(data); err != nil {
		log.Println(err)
		return err
	}
	s.refreshMetadata()
	return nil
}

func (s *Store) writeMetadata(data []Metadata) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// temp file in the same dir, so that Rename is atomic
	f, err := os.CreateTemp(s.storePath, "metadata.json.*")
	if err != nil {
		return fmt.Errorf("error creating metadata file: %w", err)
	}
	defer os.Remove(f.Name()) // no-op after a successful rename

	err = json.NewEncoder(f).Encode(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return fmt.Errorf("error encoding metadata file: %w", err)
	}

	if err := os.Rename(f.Name(), s.metadataPath()); err != nil {
		return fmt.Errorf("error renaming metadata file: %w", err)
	}
	return nil
}

func (s *Store) refreshMetadata() {
	s.mu.Lock()
	defer s.mu.Unlock()

	var meta []Metadata
	f, err := os.ReadFile(s.metadataPath())
	if err != nil {
		log.Fatalf("Error reading metadata file: %v", err)
	}
	if err := json.Unmarshal(f, &meta); err != nil {
		log.Fatalf("Error unmarshalling metadata file: %v", err)
	}

	s.data = meta
}
