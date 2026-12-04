package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func ParseMessage(r io.Reader) (interface{}, error) {
	lineScanner := bufio.NewScanner(r)
	data, err := parseData(lineScanner)

	if err != nil {
		return nil, err
	}

	return data, nil
}

func parseData(sc *bufio.Scanner) (interface{}, error) {
	if !sc.Scan() {
		if sc.Err() == nil {
			return nil, io.EOF
		} else {
			return nil, sc.Err()
		}
	}

	buf := sc.Bytes()
	if len(buf) == 0 {
		return nil, errors.New("empty buf")
	}

	switch buf[0] {
	case '*':
		return parseArray(sc)
	case ':':
		return parseInt(sc)
	case '$':
		return parseString(sc)
	default:
		return nil, errors.New(
			fmt.Sprintf("Unrecognized type %v, for message %v", string(buf[0]), string(buf)))
	}
}

func parseArray(sc *bufio.Scanner) ([]interface{}, error) {
	parts := strings.Split(sc.Text(), "*")
	length, err := strconv.Atoi(parts[1])
	if err != nil {
		return nil, err
	}

	slice := make([]interface{}, 0, length)

	for i := 0; i < length; i++ {
		dataType, err := parseData(sc)
		if err != nil {
			return nil, fmt.Errorf("array elem %w", err)
		}
		slice = append(slice, dataType)
	}

	return slice, nil
}

func parseInt(sc *bufio.Scanner) (int, error) {
	parts := strings.Split(sc.Text(), ":")
	number, err := strconv.Atoi(parts[1])
	if err != nil {
		return -1, err
	}

	return number, nil
}

func parseString(sc *bufio.Scanner) (string, error) {
	parts := strings.Split(sc.Text(), "$")
	length, err := strconv.Atoi(parts[1])
	if err != nil {
		return "", err
	}

	if length == -1 {
		return "", nil
	}

	if !sc.Scan() {
		return "", errors.New("empty scanner")
	}

	str := sc.Text()
	if len(str) != length {
		return "", fmt.Errorf("chars (%v) len (%v)", len(str), length)
	}

	return str, nil
}
