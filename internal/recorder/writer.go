package recorder

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const writeBufferSize = 1 << 20

type hourWriter struct {
	dir  string
	hour time.Time
	file *os.File
	buf  *bufio.Writer
	line []byte
}

func (w *hourWriter) write(m Message) error {
	receivedAt := m.ReceivedAt.UTC()
	// After, not !=, so a clock stepping back cannot reopen a finished hour.
	if w.file == nil || receivedAt.Truncate(time.Hour).After(w.hour) {
		if err := w.rotate(receivedAt); err != nil {
			return err
		}
	}
	w.line = appendLine(w.line[:0], m)
	_, err := w.buf.Write(w.line)
	return err
}

func (w *hourWriter) rotate(at time.Time) error {
	if err := w.close(); err != nil {
		return err
	}
	dir := filepath.Join(w.dir, at.Format("date=2006-01-02"), at.Format("hour=15"))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	name := filepath.Join(dir, at.Format("hfp-150405.tsv"))
	file, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	w.file = file
	w.hour = at.Truncate(time.Hour)
	w.buf = bufio.NewWriterSize(file, writeBufferSize)
	return nil
}

func (w *hourWriter) flush() error {
	if w.file == nil {
		return nil
	}
	return w.buf.Flush()
}

func (w *hourWriter) close() error {
	if w.file == nil {
		return nil
	}
	err := errors.Join(w.buf.Flush(), w.file.Sync(), w.file.Close())
	if err != nil {
		err = fmt.Errorf("close %s: %w", w.file.Name(), err)
	}
	w.file = nil
	return err
}

func appendLine(buf []byte, m Message) []byte {
	buf = strconv.AppendInt(buf, m.ReceivedAt.UnixNano(), 10)
	buf = append(buf, '\t')
	buf = append(buf, m.Topic...)
	buf = append(buf, '\t')
	buf = append(buf, m.Payload...)
	return append(buf, '\n')
}
