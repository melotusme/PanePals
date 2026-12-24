package play

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

// Only these keys may select a directory, even when restoring saved preferences.
var Styles = [...]struct{ Key, Label string }{
	{"", "暖彩绘本"}, {"clay", "黏土定格"}, {"felt", "羊毛毡"}, {"cardboard", "纸板箱"}, {"crochet", "钩织玩偶"}, {"fabric", "布偶拼布"},
}

func StyleIndex(key string) int {
	return slices.IndexFunc(Styles[:], func(s struct{ Key, Label string }) bool { return s.Key == key })
}

func realFolder(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.IsDir()
}

// Resolve once per switch. Every source for an actor, including lazy tap and
// jump strips, must come from the same directory as its standing pose.
func StyleDirs(packsRoot, key string, ids []string) ([]string, bool) {
	root := filepath.Join(packsRoot, "..", "Styles")
	folder := filepath.Join(root, key)
	if StyleIndex(key) < 0 || key != "" && (!realFolder(root) || !realFolder(folder)) {
		return nil, false
	}
	dirs := make([]string, len(ids))
	found := key == ""
	for i, id := range ids {
		if !filepath.IsLocal(id) || filepath.Base(id) != id || id == "." {
			return nil, false
		}
		dirs[i] = filepath.Join(packsRoot, id)
		if key == "" {
			continue
		}
		dir := filepath.Join(folder, id)
		if _, err := os.Lstat(dir); os.IsNotExist(err) {
			continue
		}
		if !realFolder(dir) {
			return nil, false
		}
		dirs[i] = dir
		found = true
	}
	return dirs, found
}

// Decode into a separate cast. A broken override must never partially switch a pair.
func StyledCast(packsRoot, key string, ids []string) (Cast, []string, error) {
	dirs, ok := StyleDirs(packsRoot, key, ids)
	if !ok {
		return nil, nil, fmt.Errorf("unknown or unavailable style")
	}
	next := make(Cast, len(ids))
	for i, dir := range dirs {
		if !realFolder(dir) {
			return nil, nil, fmt.Errorf("invalid pack directory")
		}
		meta := filepath.Join(dir, "pet.json")
		info, err := os.Lstat(meta)
		if err != nil || !info.Mode().IsRegular() || info.Size() > 65536 {
			return nil, nil, fmt.Errorf("invalid metadata")
		}
		data, err := os.ReadFile(meta)
		var m struct{ ID, DisplayName string }
		if err != nil || json.Unmarshal(data, &m) != nil || m.ID != ids[i] || m.DisplayName == "" || len([]rune(m.DisplayName)) > 40 {
			return nil, nil, fmt.Errorf("invalid character identity")
		}
		next[i], err = Load(dir)
		if err != nil {
			return nil, nil, err
		}
	}
	return next, dirs, nil
}
