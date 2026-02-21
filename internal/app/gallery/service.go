package gallery

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
)

type Config struct {
	LibraryPaths   []string        `json:"library_paths"`
	Theme          string          `json:"theme"`
	DefaultSort    string          `json:"default_sort"`
	DefaultView    string          `json:"default_view"`
	PaginationMode string          `json:"pagination_mode"`
	Slideshow      SlideshowConfig `json:"slideshow"`
}

type SlideshowConfig struct {
	SpeedMS    int    `json:"speed_ms"`
	Transition string `json:"transition"`
	Autoplay   bool   `json:"autoplay"`
	Loop       bool   `json:"loop"`
}

type MediaItem struct {
	Path    string    `json:"path"`
	Name    string    `json:"name"`
	Type    string    `json:"type"`
	SubType string    `json:"sub_type"`
	ModTime time.Time `json:"mod_time"`
}

type Service struct {
	mu         sync.RWMutex
	config     Config
	configPath string
	execDir    string
	defaultDir string
	media      []MediaItem
}

func NewService() (*Service, error) {
	execPath, err := os.Executable()
	if err != nil {
		return nil, err
	}
	execDir := filepath.Dir(execPath)
	defaultDir := resolveDefaultLibraryDir(execDir)

	configPath, err := resolveConfigPath()
	if err != nil {
		return nil, err
	}

	s := &Service{
		configPath: configPath,
		execDir:    execDir,
		defaultDir: defaultDir,
	}

	if err := s.loadOrCreateConfig(); err != nil {
		return nil, err
	}
	if err := s.rescanLocked(); err != nil {
		return nil, err
	}

	return s, nil
}

func (s *Service) ConfigPath() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.configPath
}

func (s *Service) Config() Config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.config
}

func (s *Service) MediaCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.media)
}

func (s *Service) NeedsSetup() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.media) == 0
}

func (s *Service) UpdateConfig(cfg Config) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.config = s.normalizeConfig(cfg)
	if err := s.saveConfigLocked(); err != nil {
		return err
	}
	return s.rescanLocked()
}

func (s *Service) loadOrCreateConfig() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := os.MkdirAll(filepath.Dir(s.configPath), 0o755); err != nil {
		return err
	}

	content, err := os.ReadFile(s.configPath)
	if errors.Is(err, os.ErrNotExist) {
		s.config = s.defaultConfig()
		return s.saveConfigLocked()
	}
	if err != nil {
		return err
	}

	var cfg Config
	if err := json.Unmarshal(content, &cfg); err != nil {
		return err
	}
	s.config = s.normalizeConfig(cfg)
	return s.saveConfigLocked()
}

func (s *Service) saveConfigLocked() error {
	encoded, err := json.MarshalIndent(s.config, "", "  ")
	if err != nil {
		return err
	}
	encoded = append(encoded, '\n')
	return os.WriteFile(s.configPath, encoded, 0o644)
}

func (s *Service) defaultConfig() Config {
	return Config{
		LibraryPaths:   []string{s.defaultDir},
		Theme:          "system",
		DefaultSort:    "date_desc",
		DefaultView:    "grid",
		PaginationMode: "page",
		Slideshow: SlideshowConfig{
			SpeedMS:    3000,
			Transition: "fade",
			Autoplay:   false,
			Loop:       true,
		},
	}
}

func (s *Service) normalizeConfig(cfg Config) Config {
	if len(cfg.LibraryPaths) == 0 {
		cfg.LibraryPaths = []string{s.defaultDir}
	}

	uniquePaths := make([]string, 0, len(cfg.LibraryPaths))
	seen := map[string]struct{}{}
	for _, p := range cfg.LibraryPaths {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		abs, err := filepath.Abs(p)
		if err != nil {
			abs = p
		}
		if _, exists := seen[abs]; exists {
			continue
		}
		seen[abs] = struct{}{}
		uniquePaths = append(uniquePaths, abs)
	}

	if len(uniquePaths) == 0 {
		uniquePaths = []string{s.defaultDir}
	}
	if len(uniquePaths) == 1 && isTemporaryBuildDir(uniquePaths[0]) {
		uniquePaths[0] = s.defaultDir
	}
	cfg.LibraryPaths = uniquePaths

	if cfg.Theme == "" {
		cfg.Theme = "system"
	}
	if cfg.DefaultSort == "" {
		cfg.DefaultSort = "date_desc"
	}
	if cfg.DefaultView == "" {
		cfg.DefaultView = "grid"
	}
	if cfg.PaginationMode == "" {
		cfg.PaginationMode = "page"
	}
	if cfg.Slideshow.SpeedMS <= 0 {
		cfg.Slideshow.SpeedMS = 3000
	}
	if cfg.Slideshow.Transition == "" {
		cfg.Slideshow.Transition = "fade"
	}

	return cfg
}

func resolveConfigPath() (string, error) {
	if runtime.GOOS == "windows" {
		base := os.Getenv("APPDATA")
		if base == "" {
			var err error
			base, err = os.UserConfigDir()
			if err != nil {
				return "", err
			}
		}
		return filepath.Join(base, "galleryduck", "config.json"), nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".galleryduck", "config.json"), nil
}

func resolveDefaultLibraryDir(execDir string) string {
	if override := strings.TrimSpace(os.Getenv("GALLERYDUCK_LIBRARY_PATH")); override != "" {
		if abs, err := filepath.Abs(override); err == nil {
			return abs
		}
		return override
	}

	if isTemporaryBuildDir(execDir) {
		if wd, err := os.Getwd(); err == nil {
			if abs, err := filepath.Abs(wd); err == nil {
				return abs
			}
			return wd
		}
	}
	return execDir
}

func isTemporaryBuildDir(dir string) bool {
	cleanDir := strings.ToLower(filepath.Clean(dir))
	tempRoot := strings.ToLower(filepath.Clean(os.TempDir()))

	if !strings.Contains(cleanDir, "go-build") {
		return false
	}
	return strings.Contains(cleanDir, tempRoot)
}

func (s *Service) rescanLocked() error {
	items, err := scanMedia(s.config.LibraryPaths)
	if err != nil {
		return err
	}
	slices.SortFunc(items, func(a, b MediaItem) int {
		switch {
		case a.ModTime.After(b.ModTime):
			return -1
		case a.ModTime.Before(b.ModTime):
			return 1
		default:
			return strings.Compare(a.Path, b.Path)
		}
	})
	s.media = items
	return nil
}
