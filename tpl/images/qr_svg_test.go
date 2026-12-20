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
	"encoding/xml"
	"image/color"
	"math"
	"strconv"
	"strings"
	"testing"

	qt "github.com/frankban/quicktest"
	"github.com/gohugoio/qr"
)

func TestQRSVGGeometry(t *testing.T) {
	t.Parallel()
	c := qt.New(t)

	type svgPath struct {
		Fill          string `xml:"fill,attr"`
		FillOpacity   string `xml:"fill-opacity,attr"`
		Stroke        string `xml:"stroke,attr"`
		StrokeOpacity string `xml:"stroke-opacity,attr"`
		D             string `xml:"d,attr"`
	}
	type svgDoc struct {
		Width   int       `xml:"width,attr"`
		Height  int       `xml:"height,attr"`
		ViewBox string    `xml:"viewBox,attr"`
		Paths   []svgPath `xml:"path"`
	}

	texts := []string{
		"a",
		"https://gohugo.io",
		"https://gohugo.io/functions/images/qr/",
	}
	levels := []qr.Level{qr.L, qr.M, qr.Q, qr.H}

	for _, text := range texts {
		for _, level := range levels {
			code, err := qr.Encode(text, qr.Options{Level: level, Scale: 2})
			c.Assert(err, qt.IsNil)

			var doc svgDoc
			err = xml.Unmarshal(qrSVG(code), &doc)
			c.Assert(err, qt.IsNil, qt.Commentf("text=%q level=%d", text, level))

			total := code.Size + 2*qrQuietZone
			dim := total * code.Scale
			c.Assert(doc.Width, qt.Equals, dim)
			c.Assert(doc.Height, qt.Equals, dim)
			c.Assert(doc.ViewBox, qt.Equals, "0 0 "+strconv.Itoa(total)+" "+strconv.Itoa(total))
			c.Assert(doc.Paths, qt.HasLen, 2)
			c.Assert(doc.Paths[0].Fill, qt.Equals, "#fff")
			c.Assert(doc.Paths[1].Fill, qt.Equals, "none")
			c.Assert(doc.Paths[1].Stroke, qt.Equals, "#000")

			grid := make([][]bool, total)
			for y := range total {
				grid[y] = make([]bool, total)
			}

			parseQRSVGPath(c, doc.Paths[1].D, grid)

			for y := range total {
				for x := range total {
					want := code.Black(x-qrQuietZone, y-qrQuietZone)
					c.Assert(grid[y][x], qt.Equals, want, qt.Commentf("text=%q level=%d (%d,%d)", text, level, x, y))
				}
			}
		}
	}
}

func parseQRSVGPath(c *qt.C, d string, grid [][]bool) {
	c.Helper()
	var x, y float64
	i := 0
	readNum := func() float64 {
		for i < len(d) && d[i] == ' ' {
			i++
		}
		start := i
		if i < len(d) && d[i] == '-' {
			i++
		}
		for i < len(d) && (d[i] >= '0' && d[i] <= '9' || d[i] == '.') {
			i++
		}
		v, err := strconv.ParseFloat(d[start:i], 64)
		c.Assert(err, qt.IsNil, qt.Commentf("d=%q pos=%d", d, start))
		return v
	}

	for i < len(d) {
		cmd := d[i]
		i++
		switch cmd {
		case 'M':
			x = readNum()
			y = readNum()
		case 'm':
			x += readNum()
			y += readNum()
		case 'h':
			dx := readNum()
			yi := int(math.Floor(y))
			c.Assert(y-float64(yi), qt.Equals, 0.5)
			x0 := int(x)
			x1 := int(x + dx)
			c.Assert(x0 >= 0 && x1 <= len(grid[yi]) && x1 > x0, qt.IsTrue)
			for px := x0; px < x1; px++ {
				grid[yi][px] = true
			}
			x += dx
		default:
			c.Fatalf("unexpected SVG path command %q in %q", cmd, d)
		}
	}
}

func TestQRSVGOptions(t *testing.T) {
	t.Parallel()
	c := qt.New(t)

	// Default colors and scale affecting width/height only.
	code, err := qr.Encode("https://gohugo.io", qr.Options{Level: qr.M, Scale: 3})
	c.Assert(err, qt.IsNil)
	total := code.Size + 2*qrQuietZone
	svg := string(qrSVG(code))
	c.Assert(svg, qt.Contains, `viewBox="0 0 `+strconv.Itoa(total)+` `+strconv.Itoa(total)+`"`)
	c.Assert(svg, qt.Contains, `width="`+strconv.Itoa(total*3)+`" height="`+strconv.Itoa(total*3)+`"`)
	c.Assert(svg, qt.Contains, `shape-rendering="crispEdges"`)
	c.Assert(svg, qt.Contains, `<path fill="#fff" d="M0 0h`)
	c.Assert(svg, qt.Contains, `<path fill="none" stroke="#000" d="M`)

	// Transparent background omits background path.
	code, err = qr.Encode("https://gohugo.io", qr.Options{Level: qr.M, Scale: 2, BgColor: color.NRGBA{0xff, 0xff, 0xff, 0}})
	c.Assert(err, qt.IsNil)
	svg = string(qrSVG(code))
	c.Assert(strings.Contains(svg, `<path fill="#`), qt.IsFalse)
	c.Assert(svg, qt.Contains, `<path fill="none" stroke="#000"`)

	// Custom opaque colors.
	code, err = qr.Encode("https://gohugo.io", qr.Options{
		Level:   qr.M,
		Scale:   2,
		FgColor: color.NRGBA{0x00, 0x00, 0x80, 0xff},
		BgColor: color.NRGBA{0xff, 0xff, 0x00, 0xff},
	})
	c.Assert(err, qt.IsNil)
	svg = string(qrSVG(code))
	c.Assert(svg, qt.Contains, `<path fill="#ff0" d="M0 0h`)
	c.Assert(svg, qt.Contains, `<path fill="none" stroke="#000080" d="M`)

	// Semi-transparent colors use fill-opacity / stroke-opacity instead of 8-digit hex.
	code, err = qr.Encode("https://gohugo.io", qr.Options{
		Level:   qr.M,
		Scale:   2,
		FgColor: color.NRGBA{0x00, 0x00, 0x80, 0x80},
		BgColor: color.NRGBA{0xff, 0xff, 0x00, 0x40},
	})
	c.Assert(err, qt.IsNil)
	svg = string(qrSVG(code))
	c.Assert(svg, qt.Contains, `<path fill="#ff0" fill-opacity="0.251" d="M0 0h`)
	c.Assert(svg, qt.Contains, `<path fill="none" stroke="#000080" stroke-opacity="0.502" d="M`)

	// Fully transparent foreground omits foreground path.
	code, err = qr.Encode("https://gohugo.io", qr.Options{Level: qr.M, Scale: 2, FgColor: color.NRGBA{0, 0, 0, 0}})
	c.Assert(err, qt.IsNil)
	svg = string(qrSVG(code))
	c.Assert(svg, qt.Contains, `<path fill="#fff" d="M0 0h`)
	c.Assert(strings.Contains(svg, `stroke=`), qt.IsFalse)

	// Opacity boundary rounding.
	c.Assert(svgOpacity(1), qt.Equals, "0.004")
	c.Assert(svgOpacity(51), qt.Equals, "0.2")
	c.Assert(svgOpacity(254), qt.Equals, "0.996")
}
