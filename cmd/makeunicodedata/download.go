// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// ucdURL returns the unicode.org URL for a UCD file template at version,
// mirroring makeunicodedata.py's open_data.
func ucdURL(template, version string) string {
	if version == "3.2.0" {
		name := strings.Replace(template, "%s", "-"+version, 1)
		return "https://www.unicode.org/Public/3.2-Update/" + name
	}
	name := strings.Replace(template, "%s", "", 1)
	return fmt.Sprintf("https://www.unicode.org/Public/%s/ucd/%s", version, name)
}

// downloadUCD fetches one UCD file from unicode.org into dir. It is only
// called when the generator was given -download; normal and -check runs never
// use the network.
func downloadUCD(dir, template, version string) error {
	url := ucdURL(template, version)
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	local := (&ucdLoader{dir: dir}).localPath(template, version)
	if err := os.MkdirAll(filepath.Dir(local), 0o755); err != nil {
		return err
	}
	f, err := os.Create(local)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// downloadAll fetches every UCD input needed for the current and old versions.
func downloadAll(dir string) error {
	loader := &ucdLoader{dir: dir, download: true}
	versions := append([]string{unidataVersion}, oldVersions...)
	for _, version := range versions {
		templates := []string{
			tplUnicodeData, tplCompositionExcl, tplEastAsianWidth, tplUnihan,
			tplDerivedCoreProps, tplDerivedNormProps, tplLineBreak,
			tplSpecialCasing,
		}
		if version != "3.2.0" {
			templates = append(templates,
				tplDerivedBidiClass, tplNameAliases, tplNamedSequences,
				tplCaseFolding, tplGraphemeBreak, tplEmojiData, tplBlocks,
			)
		}
		for _, tpl := range templates {
			path := loader.localPath(tpl, version)
			if _, err := os.Stat(path); err == nil {
				continue
			}
			if err := downloadUCD(dir, tpl, version); err != nil {
				return err
			}
		}
	}
	return nil
}
