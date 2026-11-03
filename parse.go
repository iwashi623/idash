package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	reIsucon14 = regexp.MustCompile(`結果\s+pass=(true|false)\s+スコア=(\d+)`)
	// isucon11〜12 系: `PASSED: true` と `SCORE: 2864 (+2864 0(0%))`(base と deduction)
	rePassed  = regexp.MustCompile(`PASSED:\s*(true|false)`)
	reScoreBD = regexp.MustCompile(`SCORE:\s*(\d+)\s*\(\+(\d+)\s+(\d+)`)
	reScore   = regexp.MustCompile(`(?i)(?:スコア|score)\s*[:=]\s*(\d+)`)
	rePass    = regexp.MustCompile(`最終チェックが成功しました|pass=true|"pass"\s*:\s*true|\bPASS\b`)
	reFail    = regexp.MustCompile(`最終チェックに失敗|初期化に失敗|初期化リクエストに失敗|負荷走行を打ち切り|pass=false|"pass"\s*:\s*false|\bFAIL\b|Error [1-9]\d* \(Critical`)
)

// benchJSON はベンチが出す JSON の共通形(isucon7〜10, 13 など)。
type benchJSON struct {
	Pass     *bool    `json:"pass"`
	Success  *bool    `json:"success"`
	Score    *float64 `json:"score"`
	Messages []string `json:"messages"`
	Errors   []string `json:"errors"`
	Reason   string   `json:"reason"`
}

func (b *benchJSON) passed() (bool, bool) {
	if b.Pass != nil {
		return *b.Pass, true
	}
	if b.Success != nil {
		return *b.Success, true
	}
	return false, false
}

// ParseResult は stdout と結果ファイルの中身(無ければ nil)からスコアと pass を読み取る純粋関数。
// 順に試す: 結果ファイル → stdout 末尾の JSON → isucon14 形式 → 正規表現 → exit code だけ。
func ParseResult(stdout string, resultJSON []byte, exitCode int) Result {
	if len(resultJSON) > 0 {
		if r, ok := fromJSON(resultJSON); ok {
			return r
		}
	}
	lines := strings.Split(strings.TrimRight(stdout, "\n"), "\n")
	for i := len(lines) - 1; i >= 0 && i >= len(lines)-200; i-- {
		t := strings.TrimSpace(lines[i])
		if strings.HasPrefix(t, "{") {
			// 1 行の JSON、または複数行の { ... }(後ろに余分な出力があっても最初の値だけ読む)
			if r, ok := fromJSON([]byte(strings.Join(lines[i:], "\n"))); ok {
				return r
			}
		}
	}
	if m := reIsucon14.FindStringSubmatch(stdout); m != nil {
		score, _ := strconv.Atoi(m[2])
		return finalize(m[1] == "true", score, nil, "")
	}
	if pm := lastMatch(rePassed, stdout); pm != nil {
		passed := pm[1] == "true"
		if sm := lastMatch(reScoreBD, stdout); sm != nil {
			score, _ := strconv.Atoi(sm[1])
			base, _ := strconv.Atoi(sm[2])
			ded, _ := strconv.Atoi(sm[3])
			r := finalize(passed, score, nil, "")
			r.Base, r.Deduction = base, ded
			return r
		}
		score := 0
		if sm := lastMatch(reScore, stdout); sm != nil {
			score, _ = strconv.Atoi(sm[1])
		}
		return finalize(passed, score, nil, "")
	}
	scores := reScore.FindAllStringSubmatch(stdout, -1)
	if len(scores) > 0 {
		score, _ := strconv.Atoi(scores[len(scores)-1][1])
		passed := exitCode == 0
		if reFail.MatchString(stdout) {
			passed = false
		} else if rePass.MatchString(stdout) {
			passed = true
		}
		return finalize(passed, score, nil, "")
	}
	r := finalize(exitCode == 0, 0, nil, fmt.Sprintf("結果の読み取り方が未設定です（exit %d）", exitCode))
	r.Parsed = false
	return r
}

// lastMatch は最後に一致した部分(複数回出るときはベンチの最終行を優先)。
func lastMatch(re *regexp.Regexp, s string) []string {
	all := re.FindAllStringSubmatch(s, -1)
	if len(all) == 0 {
		return nil
	}
	return all[len(all)-1]
}

func fromJSON(b []byte) (Result, bool) {
	var j benchJSON
	if err := json.NewDecoder(strings.NewReader(string(b))).Decode(&j); err != nil {
		return Result{}, false
	}
	passed, ok := j.passed()
	if !ok && j.Score == nil {
		return Result{}, false
	}
	score := 0
	if j.Score != nil {
		score = int(*j.Score)
	}
	if !ok {
		passed = score > 0
	}
	msgs := j.Messages
	if len(msgs) == 0 {
		msgs = j.Errors
	}
	return finalize(passed, score, msgs, j.Reason), true
}

func finalize(passed bool, score int, msgs []string, reason string) Result {
	if msgs == nil {
		msgs = []string{}
	}
	if reason == "" {
		switch {
		case passed:
			reason = "実行終了"
		case len(msgs) > 0:
			reason = headline(msgs[0])
		default:
			reason = "ベンチが失敗しました"
		}
	}
	return Result{Passed: passed, Score: score, Base: score, Deduction: 0, Reason: reason, Messages: msgs, Parsed: true}
}

// headline はメッセージの先頭の節(「初期化に失敗しました: ...」の前半)を返す。
func headline(m string) string {
	if i := strings.Index(m, ": "); i > 0 {
		return m[:i]
	}
	return m
}
