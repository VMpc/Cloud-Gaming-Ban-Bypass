package main

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/andygrunwald/vdf"
	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/sys/windows/registry"
)

func doError(prefix string, err error) {
	fmt.Println("["+prefix+"]", err.Error())
	select {}
}

func dumpVDF(installPath string) map[string]any {
	f, err := os.Open(filepath.Clean(installPath + `\libraryfolders.vdf`))
	if err != nil {
		doError("[LibraryFolders]", err)
	}
	defer f.Close()

	parser := vdf.NewParser(f)

	m, err := parser.Parse()
	if err != nil {
		doError("[LibraryParser]", err)
	}

	return m
}

func main() {
	var (
		steamInstallPath string
		gmodInstallPath  string

		potentialRegistryKeys = []string{
			"SOFTWARE\\Wow6432Node\\Valve\\Steam",
			"SOFTWARE\\WOW6432Node\\Valve\\Steam",
		}
	)

	// grab the main path steam is installed in
	for _, keyPath := range potentialRegistryKeys {
		potentialKey, err := registry.OpenKey(registry.LOCAL_MACHINE, keyPath, registry.QUERY_VALUE)
		if err != nil {
			continue
		}

		potentialInstallPath, _, err := potentialKey.GetStringValue("InstallPath")
		if err != nil {
			continue
		}

		steamInstallPath = filepath.Clean(potentialInstallPath + `\steamapps`)
	}

	if steamInstallPath == "" {
		doError("[InstallPath]", fmt.Errorf("No Steam Install path found from the registry"))
	}

	vdfMap := dumpVDF(steamInstallPath)

	for _, library := range vdfMap["libraryfolders"].(map[string]any) {
		var hasGame bool

		for game := range library.(map[string]any)["apps"].(map[string]any) {
			if game == "4000" {
				hasGame = true
				break
			}
		}

		if hasGame {
			gmodInstallPath = filepath.Clean(library.(map[string]any)["path"].(string) + `\steamapps\common\GarrysMod`)
		}
	}

	if gmodInstallPath == "" {
		doError("[InstallPath]", fmt.Errorf("No Garrys Mod Install found from libraryfolders.vdf"))
	}

	// check 1
	curTime := time.Now()
	if err := os.Chtimes(filepath.Clean(gmodInstallPath+`\sourceengine\hl2_sound_vo_english_000.vpk`), curTime, curTime); err != nil {
		doError("Check 1", err)
	}

	// check 2 also bypasses other servers who store stuff in here (but also deletes normal data if they saved it in cookies)
	sqlDbPath := filepath.Clean(gmodInstallPath + `\garrysmod\cl.db`)
	db, err := sql.Open("sqlite3", sqlDbPath)
	if err != nil {
		doError("Check 2", err)
	}
	defer db.Close()

	db.Exec("DELETE FROM cookies")

	// check 3
	if err := os.Remove(filepath.Clean(gmodInstallPath + `\garrysmod\data\pcasino.jpg`)); err != nil {
		doError("Check 3", err)
	}

	doError("SUCCESS", fmt.Errorf("Successfully bypassed the ban, remember to use a vpn & turn off cloud saves for gmod"))
}
