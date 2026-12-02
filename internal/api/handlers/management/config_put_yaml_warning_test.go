package management

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
	logtest "github.com/sirupsen/logrus/hooks/test"
	textunicode "golang.org/x/text/encoding/unicode"
)

// The staging pass archives unknown v8 sections; a successful save must still warn about them.
func TestPutConfigYAMLWarnsAboutArchivedV8Sections(t *testing.T) {
	gin.SetMode(gin.TestMode)
	logger := log.StandardLogger()
	previousHooks := logger.ReplaceHooks(make(log.LevelHooks))
	previousLevel := logger.GetLevel()
	hook := logtest.NewLocal(logger)
	logger.SetLevel(log.WarnLevel)
	t.Cleanup(func() {
		logger.ReplaceHooks(previousHooks)
		logger.SetLevel(previousLevel)
	})

	_, _, router := newFullDocumentHandler(t)
	const plain = "config-version: 8\nsome-obsolete-legacy-block:\n  alpha: 1\n"
	bodies := []string{plain}
	for _, order := range []textunicode.Endianness{textunicode.LittleEndian, textunicode.BigEndian} {
		encoded, err := textunicode.UTF16(order, textunicode.UseBOM).NewEncoder().String(plain)
		if err != nil {
			t.Fatal(err)
		}
		bodies = append(bodies, encoded)
	}
	for _, body := range bodies {
		hook.Reset()
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/v0/management/config.yaml", strings.NewReader(body)))
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
		}
		var warned int
		for _, entry := range hook.AllEntries() {
			if strings.Contains(entry.Message, `"some-obsolete-legacy-block" commented out`) {
				warned++
			}
		}
		if warned != 1 {
			t.Fatalf("warned %d times about the archived section, want 1: %+v", warned, hook.AllEntries())
		}
	}
}
