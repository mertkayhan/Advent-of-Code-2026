package day4

type TestCase struct {
	instruction string
	count       int
}

var testCases = []TestCase{
	{instruction: "rgbrgbrgbr", count: 3},
	{instruction: "?rv", count: 2},
	{instruction: "o??v???y", count: 5},
	{instruction: "??bg?v??", count: 4},
	{instruction: "??b?????", count: 1},
	{instruction: "???", count: 1},
	// {instruction: "r?g", count: 3},
}
