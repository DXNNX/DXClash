// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package runtimedeps

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"dxclash/internal/paths"
	"dxclash/internal/text"
)

func Dir() (string, error) { return unpackOnce() }

var unpackOnce = sync.OnceValues(unpack)

func File(rel string) (string, bool) {
	root, err := Dir()
	if err != nil {
		log.Printf(text.LogRuntimeFailed, err)
		return "", false
	}
	p := filepath.Join(root, filepath.FromSlash(rel))
	if _, err := os.Stat(p); err != nil {
		return "", false
	}
	return p, true
}

func unpack() (string, error) {
	archives := payloads()
	if len(archives) == 0 {
		return "", errors.New(text.ErrNoPayload)
	}
	root := filepath.Join(paths.DataDir(), text.DirRuntime, stamp(archives))
	stampFile := filepath.Join(root, text.FileRuntimeStamp)
	if _, err := os.Stat(stampFile); err == nil {
		return root, nil
	}

	log.Printf(text.LogRuntimeUnpack, root)
	staging := root + text.SuffixTemp
	if err := os.RemoveAll(staging); err != nil {
		return "", err
	}
	names := make([]string, 0, len(archives))
	for name := range archives {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if err := extract(archives[name], staging); err != nil {
			return "", fmt.Errorf(text.ErrPayloadRead, name, err)
		}
	}
	if err := os.WriteFile(stampFile[:0]+filepath.Join(staging, text.FileRuntimeStamp),
		[]byte(stamp(archives)), paths.FileMode); err != nil {
		return "", err
	}
	_ = os.RemoveAll(root)
	if err := os.Rename(staging, root); err != nil {
		return "", err
	}
	log.Printf(text.LogRuntimeReady, root)
	return root, nil
}

func stamp(archives map[string][]byte) string {
	names := make([]string, 0, len(archives))
	for name := range archives {
		names = append(names, name)
	}
	sort.Strings(names)
	h := sha256.New()
	for _, name := range names {
		h.Write([]byte(name))
		h.Write(archives[name])
	}
	return hex.EncodeToString(h.Sum(nil))[:text.RuntimeStampWidth]
}

func extract(archive []byte, dst string) error {
	r, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return err
	}
	for _, f := range r.File {
		target, err := safeJoin(dst, f.Name)
		if err != nil {
			return err
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, paths.DirMode); err != nil {
				return err
			}
			continue
		}
		if err := writeEntry(f, target); err != nil {
			return err
		}
	}
	return nil
}

func safeJoin(dst, name string) (string, error) {
	target := filepath.Join(dst, filepath.FromSlash(name))
	if !strings.HasPrefix(target, filepath.Clean(dst)+string(os.PathSeparator)) {
		return "", fmt.Errorf(text.ErrPayloadEscape, name)
	}
	return target, nil
}

func writeEntry(f *zip.File, target string) error {
	if err := os.MkdirAll(filepath.Dir(target), paths.DirMode); err != nil {
		return err
	}
	src, err := f.Open()
	if err != nil {
		return err
	}
	defer src.Close()
	out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, paths.FileMode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, src); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
