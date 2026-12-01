package main

import (
	"context"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

// 初回待機時間・周期・揺らぎ幅のデフォルト設定（必要に応じて変更可能）
const (
	defaultInitialWaitSec = 5.0  // 起動後、初回出力までの待機秒数（数秒）
	defaultIntervalSec    = 60.0 // 2回目以降の追記周期（基準60秒）
	defaultJitterSec      = 3.0  // ±数秒の揺らぎ幅
)

// レコード途中の改行を取り除き、末尾にのみ改行（\n）を付与する
func formatSingleRecordLine(raw string) string {
	cleaned := strings.NewReplacer("\r", "", "\n", "").Replace(raw)
	return cleaned + "\n"
}

// 指定した長さの文字列を生成するための処理 formatPeriodicLine()関数内で呼び出しを想定
const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func randomString(rng *rand.Rand, minLen, maxLen int) string {
	length := rng.Intn(maxLen-minLen+1) + minLen
	var b strings.Builder
	b.Grow(length)

	for i := 0; i < length; i++ {
		idx := rng.Intn(len(charset))
		b.WriteByte(charset[idx])
	}
	return b.String()
}

// 定期追記用のフォーマット（実験用に要素を詰め込んだ例）
func formatPeriodicLine(rng *rand.Rand, seq int, waited time.Duration) string {
	now := time.Now().Format(time.RFC3339)
	msg := randomString(rng, 30, 64) // 30〜64文字の文字列を生成

	raw := fmt.Sprintf(
		"ts=%s seq=%d event=periodic waited=%.2fs stringmessage=%s",
		now,
		seq,
		waited.Seconds(),
		msg,
	)
	return formatSingleRecordLine(raw)
}

// Ctrl+C 押下時に書き出す終了メッセージのフォーマット
func formatStopLine(seq int) string {
	now := time.Now().Format(time.RFC3339)
	raw := fmt.Sprintf(
		"ts=%s seq=%d event=stopped reason=SIGINT",
		now,
		seq,
	)
	return formatSingleRecordLine(raw)
}

// 排他ロックを使わず、都度オープン→追記→クローズする
func appendLineNonExclusive(path string, line string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("ファイルオープン失敗: %w", err)
	}

	if _, err := f.WriteString(line); err != nil {
		_ = f.Close()
		return fmt.Errorf("書き込み失敗: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("クローズ失敗: %w", err)
	}
	return nil
}

// context のキャンセル（Ctrl+C等）を検知しながら指定時間待機する
func waitWithContext(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func main() {
	initialSec := flag.Float64("initial-sec", defaultInitialWaitSec, "初回出力までの待機秒数")
	intervalSec := flag.Float64("interval-sec", defaultIntervalSec, "追記周期の基準秒数")
	jitterSec := flag.Float64("jitter-sec", defaultJitterSec, "追記周期の±揺らぎ秒数")
	flag.Parse()

	if flag.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "使い方: logtest [オプション] <出力ファイルパス>")
		os.Exit(2)
	}
	outPath := flag.Arg(0)

	// Ctrl+C (SIGINT) および SIGTERM を捕捉
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	seq := 0

	// 1. 初回出力前の待機（人が確認・準備するための数秒）
	initialWait := time.Duration((*initialSec) * float64(time.Second))
	if !waitWithContext(ctx, initialWait) {
		if err := appendLineNonExclusive(outPath, formatStopLine(seq)); err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			os.Exit(1)
		}
		fmt.Fprintln(os.Stderr, "初回待機中に中断されたため終了しました。")
		return
	}

	// 初回出力
	seq++
	if err := appendLineNonExclusive(outPath, formatPeriodicLine(rng, seq, initialWait)); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}

	// 2. 2回目以降は 60±数秒 の周期で追記
	for {
		offset := (rng.Float64()*2 - 1) * (*jitterSec)
		waitDur := time.Duration((*intervalSec + offset) * float64(time.Second))
		if waitDur < 100*time.Millisecond {
			waitDur = 100 * time.Millisecond
		}

		if !waitWithContext(ctx, waitDur) {
			// Ctrl+C 押下時：終了内容を書き出してから終了
			if err := appendLineNonExclusive(outPath, formatStopLine(seq)); err != nil {
				fmt.Fprintf(os.Stderr, "%v\n", err)
				os.Exit(1)
			}
			fmt.Fprintln(os.Stderr, "終了メッセージを書き出して停止しました。")
			return
		}

		seq++
		if err := appendLineNonExclusive(outPath, formatPeriodicLine(rng, seq, waitDur)); err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			os.Exit(1)
		}
	}
}
