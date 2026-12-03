package sending

import (
	"testing"

	"app/models"
)

func TestChunksHoldOneChannelAndTakeTurns(t *testing.T) {
	var messages []queuedMessage
	for id := int64(1); id <= 5; id++ {
		messages = append(messages, queuedMessage{ID: id, Channel: models.SMS})
	}
	for id := int64(6); id <= 8; id++ {
		messages = append(messages, queuedMessage{ID: id, Channel: models.Email})
	}

	chunks := Chunks(9, messages, 2)

	want := [][]int64{{1, 2}, {6, 7}, {3, 4}, {8}, {5}}
	if len(chunks) != len(want) {
		t.Fatalf("got %d chunks, want %d: %+v", len(chunks), len(want), chunks)
	}
	for i, chunk := range chunks {
		c := chunk.(SendChunk)
		if c.CampaignID != 9 || len(c.MessageIDs) != len(want[i]) {
			t.Fatalf("chunk %d = %+v, want %v", i, c, want[i])
		}
		for j, id := range want[i] {
			if c.MessageIDs[j] != id {
				t.Errorf("chunk %d = %v, want %v", i, c.MessageIDs, want[i])
			}
		}
	}
}
