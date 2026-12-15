// Package model implements the mamba-mentality shot selection model: five
// players whose mental state rises with makes and falls with misses, and a team
// that picks its shooter by a Bradley-Terry rule on mental.
package model

import (
	"encoding/json"
	"fmt"
	"os"
)

// Config is the team-generation config (keys as in the original mamba-model).
type Config struct {
	MambaNum               int     `json:"mamba_num"`              // number of "mamba" players (aces)
	MambaShotPercentage    float64 `json:"mamba_shot_percentage"`  // ace base FG%
	PlayerShotPercentage   float64 `json:"player_shot_percentage"` // others' base FG%
	MambaMental            float64 `json:"mamba_mental"`           // ace mamba mentality in [0, 1]
	MentalCoefficient      float64 `json:"mental_coefficient"`     // eta
	HealRate               float64 `json:"heal_rate"`              // mental recovery of non-shooters
	ShotAccuracyRate       float64 `json:"shot_accuracy_rate"`     // eta_p
	LogisticK              float64 `json:"logistic_k"`             // slope of the accuracy logistic
	LogisticX0             float64 `json:"logistic_x0"`            // n_d of the accuracy logistic
	FallbackShotPercentage float64 `json:"fallback_shot_percentage"`
	OT                     float64 `json:"ot"` // weight of "nobody takes the shot" in the selection
}

// TeamMamba is the average mamba mentality the generator keeps for the team.
const TeamMamba = 0.5

// LoadConfig reads a JSON config; ot defaults to 0.5.
func LoadConfig(path string) (Config, error) {
	c := Config{OT: 0.5}
	b, err := os.ReadFile(path)
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(b, &c); err != nil {
		return c, err
	}
	return c, c.Validate()
}

func (c Config) Validate() error {
	if c.MambaNum < 0 || c.MambaNum > NumPlayers {
		return fmt.Errorf("mamba_num must be in [0, %d]", NumPlayers)
	}
	return nil
}

// NewTeam builds the five players: MambaNum aces first, then role players whose
// mamba mentality keeps the team average at TeamMamba.
func NewTeam(c Config) *Team {
	t := &Team{cfg: c}
	others := TeamMamba
	if c.MambaNum < NumPlayers {
		others = (NumPlayers*TeamMamba - float64(c.MambaNum)*c.MambaMental) / float64(NumPlayers-c.MambaNum)
	}
	for i := range t.Players {
		base, mamba := c.PlayerShotPercentage, others
		if i < c.MambaNum {
			base, mamba = c.MambaShotPercentage, c.MambaMental
		}
		t.Players[i] = Player{Base: base, Mamba: mamba, Accuracy: base}
	}
	return t
}
