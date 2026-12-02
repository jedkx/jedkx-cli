package config

import "testing"

func TestWorkingAnimationKeys(t *testing.T) {
	c := Default()
	if c.WorkingAnimation() != "shimmer" {
		t.Fatalf("default animation is %q", c.WorkingAnimation())
	}
	if on, _ := Get(c, "claude.deck"); !on {
		t.Fatal("the mod should be on by default")
	}
	for _, a := range Animations {
		if err := Set(&c, "claude.animation", a); err != nil || c.WorkingAnimation() != a {
			t.Fatalf("set %s: %v, got %q", a, err, c.WorkingAnimation())
		}
	}
	if err := Set(&c, "claude.animation", "sparkles"); err == nil {
		t.Fatal("an unknown animation must be refused")
	}
	if err := Set(&c, "claude.deck", "on"); err != nil || c.WorkingAnimation() != "shimmer" {
		t.Fatal("claude.deck on brings the default animation back")
	}
	if err := Set(&c, "claude.deck", "off"); err != nil || c.WorkingAnimation() != "off" {
		t.Fatal("claude.deck off turns the animation off")
	}
	if v, _ := Value(c, "claude.animation"); v != "off" {
		t.Fatalf("value %q", v)
	}
}
