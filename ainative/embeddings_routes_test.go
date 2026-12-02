package ainative

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// TestEmbeddingsRoutesCarryPublicSegment guards against the embeddings surface
// regressing to paths that do not exist on the live API.
//
// Every embeddings route in this SDK omitted the /public segment, so all six
// calls 404'd against api.ainative.studio. Verified live with a control:
//
//	/api/v1/embeddings/generate          -> 404   (SDK path)
//	/api/v1/public/embeddings/generate   -> 405   (real route)
//	/api/v1/embeddings/models            -> 404
//	/api/v1/public/embeddings/models     -> 401
//	/api/v1/embeddings/health            -> 404
//	/api/v1/public/embeddings/health     -> 200
//	/api/v1/zzz-control-xyz              -> 404   (control)
//
// The control proves 404 means "route absent", not "needs auth".
//
// The unit tests were equally wrong — they asserted the same bad paths against
// an httptest server, so they passed while production was broken. That is why
// this check reads the source rather than exercising a mock: a mock will agree
// with whatever the code does.
func TestEmbeddingsRoutesCarryPublicSegment(t *testing.T) {
	for _, file := range []string{"embeddings.go", "embeddings_test.go"} {
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}

		// Any /api/v1/embeddings/... not preceded by /public is the bug.
		bad := regexp.MustCompile(`"/api/v1/embeddings/`).FindAllString(string(src), -1)
		if len(bad) > 0 {
			t.Errorf(
				"%s contains %d embeddings path(s) missing the /public segment — "+
					"these 404 on the live API",
				file, len(bad),
			)
		}

		// And the corrected form must actually be present, so this test cannot
		// pass simply because the paths were deleted.
		if !strings.Contains(string(src), `"/api/v1/public/embeddings/`) {
			t.Errorf("%s has no /api/v1/public/embeddings/ paths at all", file)
		}
	}
}
