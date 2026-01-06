// A CLI utility that reads the input data and splits each row according
// to the specified separator, after which it outputs certain columns.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/lastlife77/cut-go/internal/cutter"
)

func main() {
	fields := flag.String("f", "", "the numbers of the columns to be displayed.")
	sep := flag.String("d", "", "use a different separator (character). By default, the separator is tab ('\t').")
	isSep := flag.Bool("s", false, "only lines containing a separator.")

	flag.Parse()
	args := flag.Args()
	var file *os.File
	if len(args) > 0 {
		var err error
		file, err = os.Open(args[0])
		if err != nil {
			log.Fatal(err.Error())
		}

		defer file.Close()
	} else {
		file = os.Stdin
	}

	c := cutter.New()

	if *sep != "" {
		c.SetSep(*sep)
	}

	if *fields != "" {
		var err error
		fields, err := parseFields(*fields)
		if err != nil {
			log.Fatal(err.Error())
		}
		c.SetFields(fields)
	}

	if *isSep {
		c.SetSeparated(true)
	}

	s := bufio.NewScanner(file)
	for s.Scan() {
		str := s.Text()
		cols := c.Cut(str)
		if len(cols) > 0 {
			printCols(cols)
		}
	}
}

func printCols(strs []string) {
	for _, str := range strs {
		fmt.Printf("%s ", str)
	}
	fmt.Println()
}

func parseFields(fields string) ([]int, error) {
	res := []int{}

	splitFields := strings.Split(fields, ",")
	for _, field := range splitFields {
		if len(field) > 1 {
			nums := strings.Split(field, "-")
			if len(nums) != 2 {
				return nil, fmt.Errorf("Cannot parse this field: %v", field)
			}
			start, err := strconv.Atoi(nums[0])
			if err != nil {
				return nil, err
			}
			end, err := strconv.Atoi(nums[1])
			if err != nil {
				return nil, err
			}
			for i := start; i <= end; i++ {
				res = append(res, i)
			}
		} else {
			i, err := strconv.Atoi(field)
			if err != nil {
				return nil, err
			}
			res = append(res, i)
		}
	}

	return res, nil
}
