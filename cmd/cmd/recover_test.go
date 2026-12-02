package cmd

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/ostafen/digler/internal/disk"
	"github.com/ostafen/digler/internal/logger"
	"github.com/ostafen/digler/internal/scan"
	"github.com/ostafen/digler/pkg/dfxml"
)

func TestRecoverPartitionedImageOffset(t *testing.T) {
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, image.NewGray(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	pngBytes := pngBuf.Bytes()
	const (
		sector      = 512
		partLBA     = 4
		partSectors = 8
		pngSector   = 1
	)
	partOff := uint64(partLBA * sector)
	pngRel := uint64(pngSector * sector)
	img := make([]byte, partOff+uint64(partSectors*sector))
	img[0x1FE], img[0x1FF] = 0x55, 0xAA
	ent := 0x1BE
	img[ent+4] = byte(disk.PartitionTypeFAT32LBA)
	binary.LittleEndian.PutUint32(img[ent+8:], partLBA)
	binary.LittleEndian.PutUint32(img[ent+12:], partSectors)
	binary.LittleEndian.PutUint16(img[partOff+0x0B:], sector)
	img[partOff+0x1FE], img[partOff+0x1FF] = 0x55, 0xAA
	copy(img[partOff+pngRel:], pngBytes)
	dir := t.TempDir()
	imagePath := filepath.Join(dir, "disk.img")
	reportPath := filepath.Join(dir, "report.xml")
	if err := os.WriteFile(imagePath, img, 0644); err != nil {
		t.Fatal(err)
	}
	err := scan.Scan(imagePath, scan.Options{
		ReportFile:     reportPath,
		MaxScanSize:    uint64(len(img)),
		ScanBufferSize: 4096,
		MaxFileSize:    1 << 20,
		DisableLog:     true,
		FileExt:        []string{"png"},
		LogLevel:       logger.ErrorLevel,
	})
	if err != nil {
		t.Fatal(err)
	}
	report, err := os.Open(reportPath)
	if err != nil {
		t.Fatal(err)
	}
	defer report.Close()
	objects, err := dfxml.ReadFileObjects(bufio.NewReader(report))
	if err != nil {
		t.Fatal(err)
	}
	if len(objects) != 1 || len(objects[0].ByteRuns.Runs) != 1 {
		t.Fatalf("carved objects = %d", len(objects))
	}
	if gotOff := objects[0].ByteRuns.Runs[0].ImgOffset; gotOff != partOff+pngRel {
		t.Errorf("img_offset = %d, want %d", gotOff, partOff+pngRel)
	}
	outDir := filepath.Join(dir, "recovered")
	cmd := DefineRecoverCommand()
	if err := cmd.Flags().Set("output-dir", outDir); err != nil {
		t.Fatal(err)
	}
	if err := RunRecover(cmd, []string{imagePath, reportPath}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(outDir, objects[0].Filename))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, pngBytes) {
		t.Fatal("recovered bytes differ from the carved PNG")
	}
}
