package engine_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"path/filepath"
	"testing"
	"time"

	"dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/adapters/integrations/imageshrink"
	"dotnote/internal/adapters/integrations/synccloud/memory"
	"dotnote/internal/platform/synccodec"
	"dotnote/internal/platform/synccrypto"
)

type fixedCompression bool

func (f fixedCompression) Enabled() bool { return bool(f) }

func enableImages(item *profile, on bool) {
	item.engine.UseImages(imageshrink.New(), fixedCompression(on), item.repo)
}

func TestCompressedPhotoUploadsSmallerAndKeepsLocalOriginal(t *testing.T) {
	_, items := profiles(t, 2)
	enableImages(items[0], true)
	enableImages(items[1], true)
	photo := photoJPEG(t, 4000, 3000)
	if len(photo) < 3_000_000 {
		t.Fatalf("fixture too small: %d", len(photo))
	}
	sum := sha256.Sum256(photo)
	id := putBlobNamed(t, items[0], "phone.jpg", photo)
	addNote(t, items[0].repo, "photo", "Photo", cite(id), nil)
	syncAll(t, items...)
	local, err := items[0].files.Read(id)
	if err != nil || !bytes.Equal(sha256Bytes(local), sum[:]) {
		t.Fatal("local original changed")
	}
	plain := openedBlob(t, items[0])
	content, err := synccodec.DecodeAttachment(plain)
	if err != nil || content.Kind != "image-variant" || content.ID != id {
		t.Fatalf("%+v %v", content, err)
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(content.Data))
	if err != nil || config.Width != 2000 || len(content.Data) >= 1_000_000 {
		t.Fatalf("cloud copy %dx%d %d %v", config.Width, config.Height, len(content.Data), err)
	}
	if items[1].files.Has(id) {
		t.Fatal("second device stored the original name")
	}
	stored, found, err := items[1].repo.AttachmentAlias(context.Background(), id)
	if err != nil || !found || stored != content.Stored {
		t.Fatalf("alias %s %v %v", stored, found, err)
	}
	real, aliased, err := attachments.ResolveCited(items[1].files, func(source string) (string, bool, error) {
		return items[1].repo.AttachmentAlias(context.Background(), source)
	}, id)
	if err != nil || !aliased || real != stored {
		t.Fatal("preview resolve failed")
	}
	downloads := &blobDownloads{Client: items[1].client}
	items[1].client = downloads
	items[1].restart()
	enableImages(items[1], true)
	items[1].sync(t)
	if downloads.calls != 0 {
		t.Fatalf("downloaded again: %d", downloads.calls)
	}
}

func TestOrientedGIFSmallAndHugeImagesFollowUploadRules(t *testing.T) {
	_, items := profiles(t, 2)
	enableImages(items[0], true)
	oriented := withOrientation(photoJPEG(t, 2400, 1200), 6)
	id := putBlobNamed(t, items[0], "phone.jpg", oriented)
	addNote(t, items[0].repo, "exif", "Exif", cite(id), nil)
	items[0].sync(t)
	content, err := synccodec.DecodeAttachment(openedBlob(t, items[0]))
	if err != nil || content.Kind != "image-variant" {
		t.Fatalf("oriented %+v %v", content, err)
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(content.Data))
	if err != nil || config.Width != 1000 || config.Height != 2000 || bytes.Contains(content.Data, []byte("Exif")) {
		t.Fatalf("oriented cloud %dx%d %v", config.Width, config.Height, err)
	}

	_, gifItems := profiles(t, 2)
	enableImages(gifItems[0], true)
	gifBytes := animatedGIF(t)
	gifID := putBlobNamed(t, gifItems[0], "loop.gif", gifBytes)
	addNote(t, gifItems[0].repo, "gif", "GIF", cite(gifID), nil)
	gifItems[0].sync(t)
	content, err = synccodec.DecodeAttachment(openedBlob(t, gifItems[0]))
	if err != nil || content.Kind != "blob" || !bytes.Equal(content.Data, gifBytes) {
		t.Fatalf("gif %+v %v", content, err)
	}

	_, smallItems := profiles(t, 2)
	enableImages(smallItems[0], true)
	small := noisyJPEG(t, 800, 600, 80)
	smallID := putBlobNamed(t, smallItems[0], "small.jpg", small)
	addNote(t, smallItems[0].repo, "small", "Small", cite(smallID), nil)
	smallItems[0].sync(t)
	content, err = synccodec.DecodeAttachment(openedBlob(t, smallItems[0]))
	if err != nil || content.Kind != "blob" || !bytes.Equal(content.Data, small) {
		t.Fatalf("small %+v %v", content, err)
	}

	_, hugeItems := profiles(t, 2)
	enableImages(hugeItems[0], true)
	huge := hugePNG()
	hugeID, _, err := hugeItems[0].files.Add("huge.png", huge)
	if err != nil {
		t.Fatal(err)
	}
	addNote(t, hugeItems[0].repo, "huge", "Huge", cite(hugeID), nil)
	hugeItems[0].sync(t)
	content, err = synccodec.DecodeAttachment(openedBlob(t, hugeItems[0]))
	if err != nil || content.Kind != "blob" || !bytes.Equal(content.Data, huge) {
		t.Fatalf("huge %+v %v", content, err)
	}
}

func TestCompressionOffAndFailureUploadOriginal(t *testing.T) {
	_, items := profiles(t, 2)
	enableImages(items[0], false)
	photo := photoJPEG(t, 2400, 1200)
	id := putBlobNamed(t, items[0], "phone.jpg", photo)
	addNote(t, items[0].repo, "off", "Off", cite(id), nil)
	items[0].sync(t)
	content, err := synccodec.DecodeAttachment(openedBlob(t, items[0]))
	if err != nil || content.Kind != "blob" || !bytes.Equal(content.Data, photo) {
		t.Fatalf("preference off %+v %v", content, err)
	}

	_, broken := profiles(t, 2)
	enableImages(broken[0], true)
	damaged := []byte{0xff, 0xd8, 0xff, 0x00, 0x01, 0x02, 0x03, 0x04}
	badID, _, err := broken[0].files.Add("broken.jpg", damaged)
	if err != nil {
		t.Fatal(err)
	}
	addNote(t, broken[0].repo, "bad", "Bad", cite(badID), nil)
	if err := broken[0].engine.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	status, err := broken[0].engine.Status(context.Background())
	if err != nil || status.Phase == "paused" {
		t.Fatalf("%+v %v", status, err)
	}
	content, err = synccodec.DecodeAttachment(openedBlob(t, broken[0]))
	if err != nil || content.Kind != "blob" || !bytes.Equal(content.Data, damaged) {
		t.Fatalf("damaged %+v %v", content, err)
	}
}

func TestSameOriginalSharesOneEntityAndVariantStaysSkippedForOldDecoder(t *testing.T) {
	_, items := profiles(t, 2)
	enableImages(items[0], true)
	enableImages(items[1], true)
	photo := photoJPEG(t, 2400, 1600)
	id := putBlobNamed(t, items[0], "same.jpg", photo)
	if err := items[1].files.Put(id, photo); err != nil {
		t.Fatal(err)
	}
	addNote(t, items[0].repo, "a", "A", cite(id), nil)
	addNote(t, items[1].repo, "b", "B", cite(id), nil)
	syncAll(t, items...)
	rows, err := items[0].repo.ListSyncBlobs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	live := 0
	for _, row := range rows {
		if !row.Deleted {
			live++
		}
	}
	if live != 1 {
		t.Fatalf("entities %d", live)
	}
	plain := openedBlob(t, items[0])
	if _, _, err := synccodec.DecodeBlob(plain); err == nil {
		t.Fatal("old decoder accepted variant")
	}
}

func TestOpaquePNGArrivesAsJPEGAndOriginalCanBeAttachedLater(t *testing.T) {
	_, items := profiles(t, 2)
	enableImages(items[0], true)
	enableImages(items[1], true)
	original := opaquePNG(t, 2100, 1200)
	id := putBlobNamed(t, items[0], "shot.png", original)
	addNote(t, items[0].repo, "png", "PNG", cite(id), nil)
	syncAll(t, items...)
	stored, found, err := items[1].repo.AttachmentAlias(context.Background(), id)
	if err != nil || !found || filepath.Ext(stored) != ".jpg" {
		t.Fatalf("%s %v %v", stored, found, err)
	}
	data, mime, err := items[1].files.ReadMedia(stored)
	if err != nil || mime != "image/jpeg" || len(data) == 0 {
		t.Fatalf("%s %v", mime, err)
	}
	if err := items[1].files.Put(id, original); err != nil {
		t.Fatal(err)
	}
	real, aliased, err := attachments.ResolveCited(items[1].files, func(source string) (string, bool, error) {
		return items[1].repo.AttachmentAlias(context.Background(), source)
	}, id)
	if err != nil || aliased || real != id {
		t.Fatal("original not preferred")
	}
}

func TestAliasCopyIsReuploadedWithoutRecompression(t *testing.T) {
	clock := &stepClock{now: time.Unix(1_700_000_000, 0)}
	server := memory.NewServer(0)
	client := itemsClient(server)
	items := []*profile{openProfile(t, client), openProfile(t, client)}
	for _, item := range items {
		item.clock = clock
		item.restart()
		enableImages(item, true)
	}
	activate(t, items, server)
	id := putBlobNamed(t, items[0], "phone.jpg", photoJPEG(t, 2400, 1600))
	addNote(t, items[0].repo, "one", "One", cite(id), nil)
	syncAll(t, items...)
	stored, found, err := items[1].repo.AttachmentAlias(context.Background(), id)
	if err != nil || !found {
		t.Fatal("missing alias")
	}
	before, err := items[1].files.Read(stored)
	if err != nil {
		t.Fatal(err)
	}
	editNote(t, items[0].repo, "one", "gone")
	syncAll(t, items...)
	clock.advance(31 * 24 * time.Hour)
	syncAll(t, items...)
	syncAll(t, items...)
	editNote(t, items[1].repo, "one", cite(id))
	items[1].sync(t)
	content, err := synccodec.DecodeAttachment(openedBlob(t, items[1]))
	if err != nil || content.Kind != "image-variant" || content.Stored != stored || !bytes.Equal(content.Data, before) {
		t.Fatalf("reupload %+v %v", content, err)
	}
}

func putBlobNamed(t *testing.T, item *profile, name string, data []byte) string {
	t.Helper()
	id, _, err := item.files.Add(name, data)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func sha256Bytes(data []byte) []byte {
	sum := sha256.Sum256(data)
	return sum[:]
}

func withOrientation(jpegBytes []byte, orientation int) []byte {
	tiff := []byte{'I', 'I', 42, 0, 8, 0, 0, 0, 1, 0, 0x12, 0x01, 3, 0, 1, 0, 0, 0, byte(orientation), 0, 0, 0, 0, 0, 0, 0}
	payload := append([]byte("Exif\x00\x00"), tiff...)
	segment := []byte{0xff, 0xe1, byte((len(payload) + 2) >> 8), byte(len(payload) + 2)}
	segment = append(segment, payload...)
	return append(append([]byte{0xff, 0xd8}, segment...), jpegBytes[2:]...)
}

func animatedGIF(t *testing.T) []byte {
	t.Helper()
	palette := []color.Color{color.Black, color.White}
	frame := image.NewPaletted(image.Rect(0, 0, 2, 2), palette)
	var out bytes.Buffer
	if err := gif.EncodeAll(&out, &gif.GIF{Image: []*image.Paletted{frame, frame}, Delay: []int{1, 1}}); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func hugePNG() []byte {
	raw := []byte{137, 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 13, 'I', 'H', 'D', 'R', 0, 0, 0x23, 0x28, 0, 0, 0x23, 0x28, 8, 2, 0, 0, 0, 0, 0, 0, 0}
	binary.BigEndian.PutUint32(raw[29:], crc32.ChecksumIEEE(raw[12:29]))
	return raw
}

func noisyJPEG(t *testing.T, width, height, quality int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.SetRGBA(x, y, color.RGBA{R: uint8(x*13 + y*7), G: uint8(x*3 + y*11), B: uint8(x ^ y), A: 255})
		}
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: quality}); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func photoJPEG(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			grain := uint8((x*17 + y*31) % 24)
			img.SetRGBA(x, y, color.RGBA{R: uint8(x*255/width) + grain, G: uint8(y*255/height) + grain, B: uint8((x+y)*255/(width+height)) + grain, A: 255})
		}
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func opaquePNG(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	seed := uint32(1)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			seed = seed*1664525 + 1013904223
			img.SetRGBA(x, y, color.RGBA{R: uint8(seed >> 24), G: uint8(seed >> 16), B: uint8(seed >> 8), A: 255})
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func openedBlob(t *testing.T, item *profile) []byte {
	t.Helper()
	state, err := item.repo.SyncState(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	key, err := item.secrets.LoadLibraryKey()
	if err != nil {
		t.Fatal(err)
	}
	rows, err := item.repo.ListSyncBlobs(context.Background())
	if err != nil || len(rows) == 0 {
		t.Fatalf("blobs %v", err)
	}
	row := rows[0]
	objects, err := item.client.Download(context.Background(), state.LibraryID, []string{row.ObjectID})
	if err != nil || len(objects) != 1 {
		t.Fatalf("download %v", err)
	}
	plain, err := synccrypto.Open(key, synccrypto.ObjectAAD{UserID: "user", LibraryID: state.LibraryID, EntityID: row.EntityID, ObjectID: row.ObjectID, Revision: uint64(row.Revision)}, objects[0].Data)
	if err != nil {
		t.Fatal(err)
	}
	return plain
}
