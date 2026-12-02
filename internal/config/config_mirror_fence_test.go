package config

import (
	"errors"
	"testing"
	"time"
)

// A store mirror uploads PrepareConfigFileForUploadWithOptional's bytes. An upload
// that starts while a save is failing must wait for the rollback and never see the
// rejected candidate.
func TestConfigUploadNeverReadsFailedWrite(t *testing.T) {
	path := writeUploadTestConfig(t, "port: 8317\n")
	if _, err := PrepareConfigFileForUploadWithOptional(path, false); err != nil {
		t.Fatal(err)
	}
	settled := readUploadTestConfig(t, path)
	uploaded := make(chan []byte, 1)
	errFailed := errors.New("injected write failure")
	err := withConfigFile(path, configWrite, func(f *lockedConfigFile) error {
		return replaceConfigContents(f.file, f.snapshot.data, []byte("port: 8320\n"), func() error {
			go func() {
				data, errUpload := PrepareConfigFileForUploadWithOptional(path, false)
				if errUpload != nil {
					t.Error(errUpload)
				}
				uploaded <- data
			}()
			select {
			case data := <-uploaded:
				t.Errorf("upload read %q while the save held the file", data)
			case <-time.After(200 * time.Millisecond):
			}
			return errFailed
		}, true)
	})
	if !errors.Is(err, errFailed) {
		t.Fatalf("save error = %v, want injected failure", err)
	}
	if got := string(<-uploaded); got != settled {
		t.Errorf("upload = %q, want restored %q", got, settled)
	}
}
