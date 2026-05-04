package appconfig

import "testing"

func TestMigrateFavoritesPlatform(t *testing.T) {
	c := &Config{
		Favorites: []Favorite{
			{RemotePort: 22, Platform: ""},
			{RemotePort: 0, Platform: ""},
			{RemotePort: 3389, Platform: "windows"},
		},
	}
	MigrateFavoritesPlatform(c)
	if c.Favorites[0].Platform != "linux" {
		t.Fatalf("port 22: got platform %q", c.Favorites[0].Platform)
	}
	if c.Favorites[1].Platform != "windows" || c.Favorites[1].RemotePort != 3389 {
		t.Fatalf("port 0: got %+v", c.Favorites[1])
	}
	if c.Favorites[2].Platform != "windows" {
		t.Fatalf("explicit windows mutated: %+v", c.Favorites[2])
	}
}

func TestLoadMissingFile(t *testing.T) {
	c, err := Load("/nonexistent/path/that/does/not/exist/config.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Favorites) != 0 {
		t.Fatalf("expected empty favorites, got %d", len(c.Favorites))
	}
}
