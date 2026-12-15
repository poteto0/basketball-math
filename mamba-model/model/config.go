// Package model implements the mamba-mentality shot selection model of
// poteto0/MambaModel: one ace and four role players whose mental state rises
// with makes and falls with misses, and a team that picks its shooter by a
// Bradley-Terry rule on mental.
package model

import (
	"encoding/json"
	"fmt"
	"os"
)

// Config holds the model parameters (defaults as in the original main.cpp).
type Config struct {
	Eta                    float64 `json:"eta"`                      // mental learning rate
	EtaP                   float64 `json:"eta_p"`                    // shot accuracy learning rate
	AceShotBase            float64 `json:"ace_shot_base"`            // ace s^base
	PlayerShotBase         float64 `json:"player_shot_base"`         // role players' s^base
	AceMamba               float64 `json:"ace_mamba"`                // ace mamba mentality in [0, 1]
	TeamMamba              float64 `json:"team_mamba"`               // sum of mamba over the five players
	InitialMental          float64 `json:"initial_mental"`           // mt(0)
	HealRate               float64 `json:"heal_rate"`                // non-shooters recover eta * heal_rate
	LogisticOffset         float64 `json:"logistic_offset"`          // n_d
	LogisticK              float64 `json:"logistic_k"`               // slope of the accuracy logistic
	OT                     float64 `json:"ot"`                       // weight of "nobody takes the shot"
	FallbackShotPercentage float64 `json:"fallback_shot_percentage"` // FG% of the fallback offense
}

// Default is the parameter set of the original simulation.
var Default = Config{Eta: 0.1, EtaP: 0.5, AceShotBase: 0.65, PlayerShotBase: 0.5, AceMamba: 0.9,
	TeamMamba: 2.5, InitialMental: 1, HealRate: 0.05, LogisticOffset: 5, LogisticK: 1, OT: 0.5,
	FallbackShotPercentage: 0.3}

// LoadConfig reads a JSON config on top of Default.
func LoadConfig(path string) (Config, error) {
	c := Default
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
	if c.AceMamba < 0 || c.AceMamba > 1 {
		return fmt.Errorf("ace_mamba must be in [0, 1], got %v", c.AceMamba)
	}
	if m := c.RoleMamba(); m < 0 || m > 1 {
		return fmt.Errorf("role players' mamba (team_mamba - ace_mamba)/4 = %v is outside [0, 1]", m)
	}
	return nil
}

// RoleMamba is the mamba mentality of each role player: (team_mamba - ace_mamba) / 4.
func (c Config) RoleMamba() float64 {
	return (c.TeamMamba - c.AceMamba) / (NumPlayers - 1)
}

// NewTeam builds the ace (P1) and four role players.
func NewTeam(c Config) *Team {
	t := &Team{cfg: c}
	for i := range t.Players {
		base, mamba := c.PlayerShotBase, c.RoleMamba()
		if i == Ace {
			base, mamba = c.AceShotBase, c.AceMamba
		}
		t.Players[i] = Player{Base: base, Mamba: mamba, Mental: c.InitialMental, Accuracy: base}
	}
	return t
}
