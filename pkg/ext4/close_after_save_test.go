// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package ext4

import (
	"testing"

	ext4abi "github.com/kuasar-sandbox/gvisor/pkg/abi/ext4"
)

type closeTestDevice struct {
	BlockDevice
	writes, syncs, closes int
}

func (d *closeTestDevice) WriteAt(p []byte, off int64) (int, error) {
	if off != ext4abi.SuperBlockOffset || len(p) != ext4abi.SuperBlockSize {
		panic("unexpected device write")
	}
	d.writes++
	return len(p), nil
}

func (d *closeTestDevice) Sync() error {
	d.syncs++
	return nil
}

func (d *closeTestDevice) Close() error {
	d.closes++
	return nil
}

func TestCloseAfterSave(t *testing.T) {
	for _, saved := range []bool{false, true} {
		dev := &closeTestDevice{}
		img := &Image{
			dev:      dev,
			sb:       &SuperBlock{BlockSize: 4096},
			bufCache: newMetaBufferCache(8, 4096),
			syncMode: SyncModeFsync,
		}
		if err := img.Sync(); err != nil {
			t.Fatal(err)
		}
		if dev.syncs != 1 {
			t.Fatalf("initial sync count = %d, want 1", dev.syncs)
		}
		if saved {
			if err := img.CloseAfterSave(); err != nil {
				t.Fatal(err)
			}
		}
		if err := img.Close(); err != nil {
			t.Fatal(err)
		}
		want := 1
		if saved {
			want = 0
		}
		if dev.writes != want || dev.syncs != 1+want || dev.closes != 1 {
			t.Fatalf("saved=%t, writes=%d, syncs=%d, closes=%d", saved, dev.writes, dev.syncs, dev.closes)
		}
	}
}
