package sourcedocs

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"logbook/internal/ingest"
	"logbook/internal/platform"
)

var ErrSourceChanged = errors.New("selected PDF changed; select it again")

// ApprovedPDF pins filesystem identity and the content digest read at approval.
// Its fields are private so a raw JS path cannot manufacture an approval.
type ApprovedPDF struct {
	path   string
	info   os.FileInfo
	digest [sha256.Size]byte
}

func ApprovePDF(path string) (ApprovedPDF, error) {
	abs, err := validateSourcePath(path)
	if err != nil {
		return ApprovedPDF{}, err
	}
	if !strings.EqualFold(filepath.Ext(abs), ".pdf") {
		return ApprovedPDF{}, errors.New("not a PDF file")
	}
	info, err := os.Lstat(abs)
	if err != nil {
		return ApprovedPDF{}, err
	}
	if !info.Mode().IsRegular() {
		return ApprovedPDF{}, errors.New("source must be a regular PDF file")
	}
	if info.Size() > ingest.MaxPDFFileBytes {
		return ApprovedPDF{}, fmt.Errorf("PDF exceeds %d byte limit", ingest.MaxPDFFileBytes)
	}
	// Stat the opened handle so the retained identity does not depend on a later
	// pathname lookup (in particular, Windows file IDs must be captured now).
	file, err := platform.OpenNoFollow(abs)
	if err != nil {
		return ApprovedPDF{}, err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil {
		return ApprovedPDF{}, err
	}
	if !sameSource(info, opened) {
		return ApprovedPDF{}, ErrSourceChanged
	}
	// Metadata alone cannot detect an in-place rewrite with a restored mtime.
	// Stream the bounded approval read so retained approvals hold no PDF payload.
	hash := sha256.New()
	n, err := io.Copy(hash, io.LimitReader(file, ingest.MaxPDFFileBytes+1))
	if err != nil {
		return ApprovedPDF{}, err
	}
	if n > ingest.MaxPDFFileBytes {
		return ApprovedPDF{}, fmt.Errorf("PDF exceeds %d byte limit", ingest.MaxPDFFileBytes)
	}
	after, err := file.Stat()
	if err != nil {
		return ApprovedPDF{}, err
	}
	if !sameSource(opened, after) || n != after.Size() {
		return ApprovedPDF{}, ErrSourceChanged
	}
	var digest [sha256.Size]byte
	copy(digest[:], hash.Sum(nil))
	return ApprovedPDF{path: abs, info: opened, digest: digest}, nil
}

func (source ApprovedPDF) snapshot(ctx context.Context) ([]byte, error) {
	if source.info == nil {
		return nil, errors.New("PDF is not picker-approved")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if _, err := validateSourcePath(source.path); err != nil {
		return nil, err
	}
	file, err := platform.OpenNoFollow(source.path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	before, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !sameSource(source.info, before) {
		return nil, ErrSourceChanged
	}
	payload, err := io.ReadAll(io.LimitReader(file, ingest.MaxPDFFileBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(payload)) > ingest.MaxPDFFileBytes {
		return nil, fmt.Errorf("PDF exceeds %d byte limit", ingest.MaxPDFFileBytes)
	}
	after, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !sameSource(before, after) || int64(len(payload)) != after.Size() {
		return nil, ErrSourceChanged
	}
	if sha256.Sum256(payload) != source.digest {
		return nil, ErrSourceChanged
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return payload, nil
}

func sameSource(a, b os.FileInfo) bool {
	return b.Mode().IsRegular() && os.SameFile(a, b) && a.Size() == b.Size() && a.ModTime().Equal(b.ModTime())
}
