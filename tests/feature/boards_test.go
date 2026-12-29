package feature_test

import (
	"fmt"
	"math/bits"
	"testing"

	"app/tests"
)

func TestBoardPage(t *testing.T) {
	tests.New(t).Get("/").AssertOK().
		AssertInertia("Board").
		AssertProp("runtime", "Go").
		AssertProp("total", 1_000_000)
}

func TestPatternsPackAMillionBoxes(t *testing.T) {
	client := tests.New(t)

	for pattern, expected := range map[string]int{"waves": 300_000, "tiles": 500_002, "diamonds": 250_000} {
		for _, width := range []int{10, 20, 40} {
			path := fmt.Sprintf("/api/boards/%s/%d", pattern, width)
			response := client.Get(path).AssertOK().
				AssertHeader("Content-Type", "application/octet-stream").
				AssertHeader("Cache-Control", "no-store").
				AssertHeaderContains("Server-Timing", "grid;dur=")

			if len(response.Body) != 125_000 {
				t.Fatalf("%s: expected 125000 bytes, got %d", path, len(response.Body))
			}
			checked := 0
			for i := range len(response.Body) {
				checked += bits.OnesCount8(response.Body[i])
			}
			if checked != expected {
				t.Errorf("%s: expected %d checked, got %d", path, expected, checked)
			}
		}
	}
}

func TestTileBitOrder(t *testing.T) {
	body := tests.New(t).Get("/api/boards/tiles/40").AssertOK().Body
	if body[0] != 0b11000111 || body[15] != 0b00111000 {
		t.Error("expected three checked then three empty in row one, reversed in row four")
	}
}

func TestRejectsInvalidBoards(t *testing.T) {
	client := tests.New(t)
	for _, path := range []string{"other/40", "waves/0", "tiles/41", "diamonds/abc", "waves/-1"} {
		client.Get("/api/boards/" + path).AssertNotFound()
	}
}
