package booking

import (
	"bytes"
	"io"

	"github.com/yeqown/go-qrcode/v2"
	"github.com/yeqown/go-qrcode/writer/standard"
)

// moduleSize es el tamaño en píxeles de cada cuadro del QR.
const moduleSize = 8

// nopCloser adapta un buffer a la interfaz que pide la librería.
type nopCloser struct{ io.Writer }

func (nopCloser) Close() error { return nil }

// encodeQR devuelve una imagen PNG con un QR que contiene content.
func encodeQR(content string) ([]byte, error) {
	code, err := qrcode.New(content)
	if err != nil {
		return nil, err
	}

	var buffer bytes.Buffer
	writer := standard.NewWithWriter(nopCloser{&buffer},
		// Por defecto la librería genera JPEG.
		standard.WithBuiltinImageEncoder(standard.PNG_FORMAT),
		standard.WithQRWidth(moduleSize),
	)
	if err := code.Save(writer); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}
