package shortener

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

const UserId = "e0dba740-fc4b-4977-872c-d360239e6b1a"

func TestShortLinkGenerator(t *testing.T) {
	initialLink_1 := "https://www.guru3d.com/news-story/spotted-ryzen-threadripper-pro-3995wx-processor-with-8-channel-ddr4,2.html"
	shortLink_1 := GenerateShortLink(initialLink_1, UserId)

	initialLink_2 := "https://www.eddywm.com/lets-build-a-url-shortener-in-go-with-redis-part-2-storage-layer/"
	shortLink_2 := GenerateShortLink(initialLink_2, UserId)

	initialLink_3 := "https://spectrum.ieee.org/automaton/robotics/home-robots/hello-robots-stretch-mobile-manipulator"
	shortLink_3 := GenerateShortLink(initialLink_3, UserId)


	assert.Equal(t, shortLink_1, "jTa4L57P")
	assert.Equal(t, shortLink_2, "d66yfx7N")
	assert.Equal(t, shortLink_3, "dhZTayYQ")
}

// TestShortLinkCollisions generates short codes for 1,000,000 different URLs
// and checks that no two URLs get the same code (a "collision").
//
// The generator is deterministic (same input -> same code), so this test
// gives the same result on every run.
//
// Run only this test:  go test ./shortener -run TestShortLinkCollisions -v
// Skip it (faster):    go test -short ./...
func TestShortLinkCollisions(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping 1,000,000-link collision test in -short mode")
	}

	const numLinks = 1_000_000

	// Maps each generated code to the URL that produced it.
	seen := make(map[string]string, numLinks)
	collisions := 0

	for i := 0; i < numLinks; i++ {
		url := fmt.Sprintf("https://example.com/page/%d", i)
		code := GenerateShortLink(url, UserId)

		if len(code) != 8 {
			t.Fatalf("expected an 8-character code, got %q for %s", code, url)
		}

		if firstUrl, exists := seen[code]; exists {
			collisions++
			t.Errorf("collision: %s and %s both map to %q", firstUrl, url, code)
			continue
		}
		seen[code] = url
	}

	t.Logf("generated %d links: %d distinct codes, %d collisions", numLinks, len(seen), collisions)
	assert.Equal(t, 0, collisions)
}