// Copyright 2026 The Hugo Authors. All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package images

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"strconv"

	"github.com/gohugoio/qr"
)

const qrQuietZone = 4

// qrSVG encodes c as a compact SVG using a single stroked path of horizontal
// dark module runs.
func qrSVG(c *qr.Code) []byte {
	fg := color.NRGBA{A: 0xff}
	bg := color.NRGBA{0xff, 0xff, 0xff, 0xff}
	if c.FgColor != nil {
		fg = color.NRGBAModel.Convert(c.FgColor).(color.NRGBA)
	}
	if c.BgColor != nil {
		bg = color.NRGBAModel.Convert(c.BgColor).(color.NRGBA)
	}

	total := c.Size + 2*qrQuietZone
	dim := total * c.Scale

	var buf bytes.Buffer
	buf.Grow(c.Size*c.Size*2 + 200)
	fmt.Fprintf(&buf, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" shape-rendering="crispEdges">`, dim, dim, total, total)

	if bg.A > 0 {
		buf.WriteString(`<path fill="`)
		buf.WriteString(svgHexColor(bg))
		buf.WriteByte('"')
		if bg.A < 0xff {
			buf.WriteString(` fill-opacity="`)
			buf.WriteString(svgOpacity(bg.A))
			buf.WriteByte('"')
		}
		fmt.Fprintf(&buf, ` d="M0 0h%dv%dH0z"/>`, total, total)
	}

	if fg.A > 0 {
		var num [20]byte
		curX, curY := 0, 0
		first := true
		for y := range c.Size {
			for x := 0; x < c.Size; {
				if !c.Black(x, y) {
					x++
					continue
				}
				x0 := x
				for x < c.Size && c.Black(x, y) {
					x++
				}
				px := x0 + qrQuietZone
				py := y + qrQuietZone
				if first {
					buf.WriteString(`<path fill="none" stroke="`)
					buf.WriteString(svgHexColor(fg))
					buf.WriteByte('"')
					if fg.A < 0xff {
						buf.WriteString(` stroke-opacity="`)
						buf.WriteString(svgOpacity(fg.A))
						buf.WriteByte('"')
					}
					buf.WriteString(` d="M`)
					buf.Write(strconv.AppendInt(num[:0], int64(px), 10))
					buf.WriteByte(' ')
					buf.Write(strconv.AppendInt(num[:0], int64(py), 10))
					buf.WriteString(`.5`)
					first = false
				} else {
					buf.WriteByte('m')
					buf.Write(strconv.AppendInt(num[:0], int64(px-curX), 10))
					buf.WriteByte(' ')
					buf.Write(strconv.AppendInt(num[:0], int64(py-curY), 10))
				}
				buf.WriteByte('h')
				buf.Write(strconv.AppendInt(num[:0], int64(x-x0), 10))
				curX = x + qrQuietZone
				curY = py
			}
		}
		if !first {
			buf.WriteString(`"/>`)
		}
	}

	buf.WriteString(`</svg>`)
	return buf.Bytes()
}

func svgHexColor(c color.NRGBA) string {
	if c.R>>4 == c.R&0xf && c.G>>4 == c.G&0xf && c.B>>4 == c.B&0xf {
		return fmt.Sprintf("#%x%x%x", c.R&0xf, c.G&0xf, c.B&0xf)
	}
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

func svgOpacity(a uint8) string {
	return strconv.FormatFloat(math.Round(float64(a)/255*1000)/1000, 'f', -1, 64)
}
