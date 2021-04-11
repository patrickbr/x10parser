package x10parser

import (
	// "fmt"
	"bufio"
	"os"
	"strings"
)

type X10Parser struct {
	file *os.File
	scan *bufio.Scanner

	TblName string
	Cols    map[string]int
	Charset string

	curRow []string
}

func (p X10Parser) parseLine(l string) ([]string, error) {
	ret := make([]string, 0)
	if len(l) < 4 {
		return ret, nil
	}

	inquotes := false

	sb := strings.Builder{}

	for pos, char := range l {
		if !inquotes && char == '"' {
			inquotes = true
		} else if inquotes && char == '"' && l[pos-1] == '"' {
			sb.WriteRune('"')
		} else if inquotes && char == '"' && (pos+1 >= len(l) || l[pos+1] != '"') {
			// skip
			inquotes = false
		} else if !inquotes && char == ';' {
			ret = append(ret, strings.TrimSpace(sb.String()))
			sb.Reset()
		} else {
			sb.WriteRune(char)
		}
	}

	ret = append(ret, strings.TrimSpace(sb.String()))

	return ret, nil
}

func (p *X10Parser) Open(path string) error {
	var e error
	p.file, e = os.Open(path)
	p.Cols = make(map[string]int, 0)

	if e != nil {
		return e
	}

	p.scan = bufio.NewScanner(p.file)

	for p.scan.Scan() {
		l, e := p.parseLine(p.scan.Text())
		if e != nil {
			return e
		}
		if len(l) == 0 {
			continue
		}
		if l[0] == "chs" {
			p.Charset = l[1]
		}

		if l[0] == "tbl" {
			p.TblName = l[1]
		}

		if l[0] == "atr" {
			for i, name := range l[1:] {
				p.Cols[name] = i
			}
		}

		if l[0] == "frm" {
			break
		}
	}

	if e := p.scan.Err(); e != nil {
		return e
	}

	return nil
}

func (p *X10Parser) Row() ([]string, error) {
	for p.scan.Scan() {
		l, e := p.parseLine(p.scan.Text())
		if e != nil {
			return nil, e
		}
		if len(l) == 0 {
			continue
		}
		if l[0] == "rec" && len(l) > 1 {
			return l[1:], nil
		}
	}

	return nil, nil
}
