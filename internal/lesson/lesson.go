package lesson

type Lesson struct {
	Title   string
	Hint    string
	Lines   []string
	StartRow, StartCol int
	TargetRow, TargetCol int
}

var Motions = []Lesson{
	{
		Title:     "h / l で左右移動",
		Hint:      "h = 左, l = 右",
		Lines:     []string{"Hello, Vim!"},
		StartRow:  0, StartCol: 0,
		TargetRow: 0, TargetCol: 9,
	},
	{
		Title:     "j / k で上下移動",
		Hint:      "j = 下, k = 上",
		Lines:     []string{"line one", "line two", "line three"},
		StartRow:  0, StartCol: 0,
		TargetRow: 2, TargetCol: 0,
	},
	{
		Title:     "w で単語の先頭へ",
		Hint:      "w = 次の単語の先頭",
		Lines:     []string{"the quick brown fox"},
		StartRow:  0, StartCol: 0,
		TargetRow: 0, TargetCol: 10,
	},
	{
		Title:     "b で前の単語へ",
		Hint:      "b = 前の単語の先頭",
		Lines:     []string{"the quick brown fox"},
		StartRow:  0, StartCol: 18,
		TargetRow: 0, TargetCol: 10,
	},
	{
		Title:     "e で単語の末尾へ",
		Hint:      "e = 現在の単語の末尾",
		Lines:     []string{"the quick brown fox"},
		StartRow:  0, StartCol: 0,
		TargetRow: 0, TargetCol: 2,
	},
	{
		Title:     "0 で行頭へ",
		Hint:      "0 = 行の先頭",
		Lines:     []string{"    indented line here"},
		StartRow:  0, StartCol: 20,
		TargetRow: 0, TargetCol: 0,
	},
	{
		Title:     "$ で行末へ",
		Hint:      "$ = 行の末尾",
		Lines:     []string{"go to the end of line"},
		StartRow:  0, StartCol: 0,
		TargetRow: 0, TargetCol: 20,
	},
	{
		Title:     "gg でファイル先頭へ",
		Hint:      "gg = ファイルの先頭行",
		Lines:     []string{"first line", "second line", "third line", "fourth line"},
		StartRow:  3, StartCol: 0,
		TargetRow: 0, TargetCol: 0,
	},
	{
		Title:     "G でファイル末尾へ",
		Hint:      "G = ファイルの最終行",
		Lines:     []string{"first line", "second line", "third line", "fourth line"},
		StartRow:  0, StartCol: 0,
		TargetRow: 3, TargetCol: 0,
	},
	{
		Title:     "f で文字を検索",
		Hint:      "f{char} = 行内の文字へジャンプ (例: fo)",
		Lines:     []string{"find the fox in the forest"},
		StartRow:  0, StartCol: 0,
		TargetRow: 0, TargetCol: 9,
	},
}
