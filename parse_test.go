package main

import "testing"

func TestParseJSONLine(t *testing.T) {
	out := "noise\n{\"pass\":true,\"score\":2610,\"campaign\":0,\"language\":\"Go\",\"messages\":[]}\n"
	r := ParseResult(out, nil, 0)
	if !r.Passed || r.Score != 2610 || r.Reason != "実行終了" || !r.Parsed {
		t.Fatalf("got %+v", r)
	}
}

func TestParseMultilineJSONFail(t *testing.T) {
	out := "time=... msg=\"asia 1 日目: 18 人\"\n{\n  \"pass\": false,\n  \"score\": 0,\n  \"messages\": [\n    \"初期化に失敗しました: POST /api/initialize: 応答がタイムアウトしました（上限 1m0s）\"\n  ]\n}\n"
	r := ParseResult(out, nil, 1)
	if r.Passed || r.Score != 0 || r.Reason != "初期化に失敗しました" || len(r.Messages) != 1 {
		t.Fatalf("got %+v", r)
	}
}

func TestParseMultilineJSONWithTrailingOutput(t *testing.T) {
	out := "{\n  \"pass\": true,\n  \"score\": 77,\n  \"messages\": []\n}\nbench exited\n"
	r := ParseResult(out, nil, 0)
	if !r.Passed || r.Score != 77 || len(r.Messages) != 0 {
		t.Fatalf("got %+v", r)
	}
}

func TestParseIsucon14(t *testing.T) {
	r := ParseResult("...\n結果 pass=true スコア=1234\n", nil, 0)
	if !r.Passed || r.Score != 1234 {
		t.Fatalf("got %+v", r)
	}
}

func TestParseScoreRegex(t *testing.T) {
	r := ParseResult("最終チェックが成功しました\nスコア: 3769\n", nil, 0)
	if !r.Passed || r.Score != 3769 {
		t.Fatalf("got %+v", r)
	}
	r = ParseResult("最終チェックに失敗しました\nスコア: 10\n", nil, 0)
	if r.Passed || r.Score != 10 {
		t.Fatalf("got %+v", r)
	}
}

func TestParseResultFileWins(t *testing.T) {
	r := ParseResult("garbage", []byte(`{"pass":true,"score":99,"messages":["warn"]}`), 0)
	if !r.Passed || r.Score != 99 || len(r.Messages) != 1 {
		t.Fatalf("got %+v", r)
	}
	// 結果ファイルが壊れていれば stdout に戻る
	r = ParseResult("スコア: 5", []byte(`not json`), 0)
	if r.Score != 5 {
		t.Fatalf("got %+v", r)
	}
}

func TestParseUnknown(t *testing.T) {
	r := ParseResult("nothing useful", nil, 0)
	if r.Parsed || !r.Passed || r.Score != 0 {
		t.Fatalf("got %+v", r)
	}
	r = ParseResult("nothing useful", nil, 2)
	if r.Passed {
		t.Fatalf("non-zero exit should fail: %+v", r)
	}
}

func TestParseIsucon12(t *testing.T) {
	// 失敗(初期化のタイムアウト)。exit code は 0 でも PASSED: false を優先する
	fail := "15:10:32.904872 初期化リクエストに失敗しました\n15:10:32.904880 Error 1 (Critical:0)\n15:10:32.904887 PASSED: false\n15:10:32.904890 SCORE: 0 (+0 0(1%))\n"
	r := ParseResult(fail, nil, 0)
	if r.Passed || r.Score != 0 || !r.Parsed {
		t.Fatalf("got %+v", r)
	}
	ok := "15:12:40.000000 PASSED: true\n15:12:40.000001 SCORE: 2864 (+2900 36(1%))\n"
	r = ParseResult(ok, nil, 0)
	if !r.Passed || r.Score != 2864 || r.Base != 2900 || r.Deduction != 36 {
		t.Fatalf("got %+v", r)
	}
	// PASSED の中の PASS に釣られない
	if r := ParseResult("BYPASSED something\nscore: 3\n", nil, 1); r.Passed {
		t.Fatalf("bare PASS must not match: %+v", r)
	}
}
