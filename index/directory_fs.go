//  Copyright (c) 2020 The Bluge Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// 		http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package index

import (
	"io"
	"os"

	"github.com/blugelabs/bluge/index/lock"
	segment "github.com/blugelabs/bluge_segment_api"
)

const pidFilename = "bluge.pid"

type LoadMMapFunc func(f lock.LockedFile) (*segment.Data, io.Closer, error)

type FileSystemDirectory struct {
	path string
	pid  lock.LockedFile

	newDirPerm  os.FileMode
	newFilePerm os.FileMode

	openExclusive func(path string, flag int, perm os.FileMode) (lock.LockedFile, error)
	openShared    func(path string, flag int, perm os.FileMode) (lock.LockedFile, error)

	loadMMapFunc LoadMMapFunc
}

func NewFileSystemDirectory(path string) *FileSystemDirectory {
	_ = "STUB: not implemented"
	return nil
}

func (d *FileSystemDirectory) exists() (bool, error) { _ = "STUB: not implemented"; return false, nil }

func (d *FileSystemDirectory) Setup(readOnly bool) error { _ = "STUB: not implemented"; return nil }

func (d *FileSystemDirectory) List(kind string) ([]uint64, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (d *FileSystemDirectory) Persist(kind string, id uint64, w WriterTo, closeCh chan struct{}) error {
	_ = "STUB: not implemented"
	return nil
}

func LoadMMapAlways(f lock.LockedFile) (*segment.Data, io.Closer, error) {
	_ = "STUB: not implemented"
	return nil, *new(io.Closer), nil
}

// mmap failed, try to close the file

// try to close file even if unmap failed

// try to return first error

func LoadMMapNever(f lock.LockedFile) (*segment.Data, io.Closer, error) {
	_ = "STUB: not implemented"
	return nil, *new(io.Closer), nil
}

func (d *FileSystemDirectory) SetLoadMMapFunc(f LoadMMapFunc) { _ = "STUB: not implemented"; return }

func (d *FileSystemDirectory) Load(kind string, id uint64) (*segment.Data, io.Closer, error) {
	_ = "STUB: not implemented"
	return nil, *new(io.Closer), nil
}

func (d *FileSystemDirectory) Remove(kind string, id uint64) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *FileSystemDirectory) Lock() error { _ = "STUB: not implemented"; return nil }

func (d *FileSystemDirectory) Unlock() error { _ = "STUB: not implemented"; return nil }

func (d *FileSystemDirectory) Stats() (numFilesOnDisk, numBytesUsedDisk uint64) {
	_ = "STUB: not implemented"
	return 0, 0
}

func (d *FileSystemDirectory) Sync() error { _ = "STUB: not implemented"; return nil }

func (d *FileSystemDirectory) fileName(kind string, id uint64) string {
	_ = "STUB: not implemented"
	return ""
}

type uint64Slice []uint64

func (e uint64Slice) Len() int           { _ = "STUB: not implemented"; return 0 }
func (e uint64Slice) Swap(i, j int)      { _ = "STUB: not implemented"; return }
func (e uint64Slice) Less(i, j int) bool { _ = "STUB: not implemented"; return false }

type closerFunc func() error

func (c closerFunc) Close() error { _ = "STUB: not implemented"; return nil }
