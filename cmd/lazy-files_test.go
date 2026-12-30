// Copyright (c) 2015-2022 MinIO, Inc.
//
// This file is part of MinIO Object Storage stack
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.

package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

func useTempConfigDir(t *testing.T) string {
	t.Helper()
	oldDir, oldCache, oldLoad := mcCustomConfigDir, cacheCfgV10, loadMcConfig
	t.Cleanup(func() {
		mcCustomConfigDir, cacheCfgV10, loadMcConfig = oldDir, oldCache, oldLoad
	})
	dir := filepath.Join(t.TempDir(), "mc")
	mcCustomConfigDir, cacheCfgV10 = dir, nil
	loadMcConfig = loadMcConfigFactory()
	return dir
}

func assertNotExist(t *testing.T, path string) {
	t.Helper()
	if _, e := os.Lstat(path); !os.IsNotExist(e) {
		t.Fatalf("expected %s to not exist, got %v", path, e)
	}
}

func TestConfigCreatedOnSave(t *testing.T) {
	dir := useTempConfigDir(t)

	cfg, err := loadMcConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Version != globalMCConfigVersion || len(cfg.Aliases) != 0 {
		t.Fatalf("unexpected default config: %+v", cfg)
	}
	assertNotExist(t, dir)

	cfg.Aliases["test"] = aliasConfigV10{URL: "http://localhost:9000", API: "S3v4", Path: "auto"}
	if err := saveMcConfig(cfg); err != nil {
		t.Fatal(err)
	}
	cacheCfgV10 = nil
	if cfg, err = loadConfigV10(); err != nil {
		t.Fatal(err)
	}
	if _, ok := cfg.Aliases["test"]; !ok {
		t.Fatal("alias was not persisted")
	}
	assertNotExist(t, filepath.Join(dir, globalMCCertsDir))
}

func TestConfigInaccessibleIsError(t *testing.T) {
	dir := useTempConfigDir(t)
	// A config file which exists but can't be resolved must not be mistaken
	// for a missing one.
	if e := os.MkdirAll(dir, 0o700); e != nil {
		t.Fatal(e)
	}
	path := mustGetMcConfigPath()
	if e := os.Symlink(path, path); e != nil {
		t.Skip("symlinks unavailable:", e)
	}
	if _, err := loadConfigV10(); err == nil {
		t.Fatal("expected an error")
	}
}
