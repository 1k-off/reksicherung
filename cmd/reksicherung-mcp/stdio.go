package main

import (
	"bufio"
	"context"
	"errors"
	"io"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const maxMCPFrameBytes = 64 * 1024

var errMCPFrameTooLarge = errors.New("MCP stdio frame exceeds the configured size limit")

type boundedFrameReader struct {
	reader     *bufio.Reader
	closer     io.Closer
	maxBytes   int
	frameBytes int
	pending    []byte
	pendingErr error
}

func newBoundedFrameReader(source io.ReadCloser, maxBytes int) *boundedFrameReader {
	return &boundedFrameReader{
		reader:   bufio.NewReader(source),
		closer:   source,
		maxBytes: maxBytes,
	}
}

func (reader *boundedFrameReader) Read(buffer []byte) (int, error) {
	if len(buffer) == 0 {
		return 0, nil
	}
	if len(reader.pending) > 0 {
		return reader.copyPending(buffer)
	}
	if reader.pendingErr != nil {
		err := reader.pendingErr
		reader.pendingErr = nil
		return 0, err
	}

	chunk, err := reader.reader.ReadSlice('\n')
	if len(chunk) > reader.maxBytes-reader.frameBytes {
		return 0, errMCPFrameTooLarge
	}
	reader.frameBytes += len(chunk)
	if len(chunk) > 0 && chunk[len(chunk)-1] == '\n' {
		reader.frameBytes = 0
	}
	if err != nil && !errors.Is(err, bufio.ErrBufferFull) {
		reader.pendingErr = err
	}
	if len(chunk) == 0 {
		if err != nil && !errors.Is(err, bufio.ErrBufferFull) {
			reader.pendingErr = nil
			return 0, err
		}
		return 0, nil
	}
	reader.pending = append(reader.pending[:0], chunk...)
	return reader.copyPending(buffer)
}

func (reader *boundedFrameReader) copyPending(buffer []byte) (int, error) {
	n := copy(buffer, reader.pending)
	reader.pending = reader.pending[n:]
	return n, nil
}

func (reader *boundedFrameReader) Close() error {
	if reader.closer == nil {
		return nil
	}
	return reader.closer.Close()
}

func serve(ctx context.Context, server *mcp.Server, stdin io.ReadCloser, stdout io.WriteCloser) error {
	transport := &mcp.IOTransport{
		Reader: newBoundedFrameReader(stdin, maxMCPFrameBytes),
		Writer: stdout,
	}
	return server.Run(ctx, transport)
}
