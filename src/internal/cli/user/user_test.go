package user

import (
	"testing"
	"time"

	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
)

func TestHasGained(t *testing.T) {
	cutoff := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		latest  api.HiscoreSnapshot
		earlier api.HiscoreSnapshot
		want    bool
	}{
		{
			name:    "different snapshots with higher experience have gained",
			latest:  api.HiscoreSnapshot{Id: "s2", Skills: []api.SkillSnapshot{{ActivityType: api.ActivityTypeOverall, Experience: 200}}},
			earlier: api.HiscoreSnapshot{Id: "s1", Skills: []api.SkillSnapshot{{ActivityType: api.ActivityTypeOverall, Experience: 100}}},
			want:    true,
		},
		{
			name:    "different snapshots with equal experience have not gained",
			latest:  api.HiscoreSnapshot{Id: "s2", Skills: []api.SkillSnapshot{{ActivityType: api.ActivityTypeOverall, Experience: 100}}},
			earlier: api.HiscoreSnapshot{Id: "s1", Skills: []api.SkillSnapshot{{ActivityType: api.ActivityTypeOverall, Experience: 100}}},
			want:    false,
		},
		{
			name:    "same snapshot resolved for both queries but newer than the cutoff has gained",
			latest:  api.HiscoreSnapshot{Id: "s1", Timestamp: cutoff.Add(time.Hour)},
			earlier: api.HiscoreSnapshot{Id: "s1", Timestamp: cutoff.Add(time.Hour)},
			want:    true,
		},
		{
			name:    "same snapshot resolved for both queries but older than the cutoff has not gained",
			latest:  api.HiscoreSnapshot{Id: "s1", Timestamp: cutoff.Add(-time.Hour)},
			earlier: api.HiscoreSnapshot{Id: "s1", Timestamp: cutoff.Add(-time.Hour)},
			want:    false,
		},
		{
			name:    "a single snapshot exactly at the cutoff has not gained",
			latest:  api.HiscoreSnapshot{Id: "s1", Timestamp: cutoff},
			earlier: api.HiscoreSnapshot{Id: "s1", Timestamp: cutoff},
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := hasGained(tt.latest, tt.earlier, cutoff); got != tt.want {
				t.Fatalf("expected hasGained to return %v, got %v", tt.want, got)
			}
		})
	}
}
