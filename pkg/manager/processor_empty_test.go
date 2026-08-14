package manager

import (
	"testing"

	debridTypes "github.com/sirrobot01/decypharr/pkg/debrid/types"
)

func TestIsEmptyDownloadedTorrent(t *testing.T) {
	t.Parallel()

	if isEmptyDownloadedTorrent(nil) {
		t.Fatal("nil torrent should not be treated as empty-downloaded")
	}

	downloading := &debridTypes.Torrent{
		Status: debridTypes.TorrentStatusDownloading,
		Files:  map[string]debridTypes.File{},
	}
	if isEmptyDownloadedTorrent(downloading) {
		t.Fatal("downloading torrents may not have files yet")
	}

	ok := &debridTypes.Torrent{
		Status: debridTypes.TorrentStatusDownloaded,
		Files:  map[string]debridTypes.File{"ep.mkv": {Name: "ep.mkv", Size: 1}},
	}
	if isEmptyDownloadedTorrent(ok) {
		t.Fatal("downloaded torrent with files is usable")
	}

	empty := &debridTypes.Torrent{
		Status: debridTypes.TorrentStatusDownloaded,
		Files:  map[string]debridTypes.File{},
	}
	if !isEmptyDownloadedTorrent(empty) {
		t.Fatal("downloaded torrent with no files must be rejected")
	}
}
