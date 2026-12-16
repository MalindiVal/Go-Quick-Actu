package sources

import "testing"

func TestServiceGetAll(t *testing.T) {
	service := NewService()

	got := service.GetAll()

	if len(got) != len(FeedSources) {
		t.Errorf("GetAll() retourne %d sources, attendu %d", len(got), len(FeedSources))
	}
}

func TestServiceGetVideoSources(t *testing.T) {
	service := NewService()

	got := service.GetVideoSources()

	if len(got) == 0 {
		t.Fatal("aucune source vidéo retournée")
	}
}

func TestServiceGetFactCheckSources(t *testing.T) {
	service := NewService()

	got := service.GetFactCheckSources()

	if len(got) == 0 {
		t.Fatal("aucune source de fact-checking retournée")
	}
}
