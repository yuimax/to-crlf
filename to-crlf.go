package main

import (
	"bytes"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

func main() {
	dryRun := flag.Bool("dry-run", false, "")
	flag.CommandLine.SetOutput(os.Stdout)
	flag.Usage = func() {
		fmt.Println("Usage: ", os.Args[0], "[-dry-run] <target-directory>")
		fmt.Println(" -dry-run: 実際のファイル書き換えを行わず、変換対象の情報のみ表示します")
	}
	flag.Parse()

	if flag.NArg() < 1 {
		flag.Usage()
		os.Exit(1)
	}

	targetDir := flag.Arg(0)
	info, err := os.Stat(targetDir)
	if err != nil {
		fmt.Printf("[ERROR] アクセスできません: %s (%v)\n", targetDir, err)
		os.Exit(1)
	}
	if !info.IsDir() {
		fmt.Printf("[ERROR] ディレクトリではありません: %s\n", targetDir)
		os.Exit(1)
	}

	if *dryRun {
		fmt.Println("=== DRY-RUN モード（ファイルは変更されません） ===")
	}

	var scannedCount, targetCount, convertedCount, errorCount int

	err = filepath.WalkDir(targetDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			fmt.Printf("[ERROR] アクセス失敗: %s (%v)\n", path, err)
			errorCount++
			return nil
		}

		// .git などの隠しディレクトリはスキップ
		if d.IsDir() {
			if d.Name() != "." && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}

		scannedCount++

		// シンボリックリンク等は除外（通常ファイルのみ処理）
		if !d.Type().IsRegular() {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Printf("[ERROR] 読み込み失敗: %s (%v)\n", path, err)
			errorCount++
			return nil
		}

		// 空ファイルやバイナリファイルはスキップ
		if len(data) == 0 || isBinary(data) {
			return nil
		}

		// 改行コードの判定と変換
		converted, hasLF, hasCR := convertToCRLF(data)
		if !hasLF && !hasCR {
			// すでにすべて CRLF、または改行が存在しないファイル
			return nil
		}

		targetCount++
		detectedTypes := formatDetectedTypes(hasLF, hasCR)

		if *dryRun {
			fmt.Printf("[DRY-RUN] 対象: %s (検出: %s)\n", path, detectedTypes)
		} else {
			fileInfo, err := d.Info()
			if err != nil {
				fmt.Printf("[ERROR] ファイル情報取得失敗: %s (%v)\n", path, err)
				errorCount++
				return nil
			}

			// 元のパーミッションを維持して上書き
			if err := os.WriteFile(path, converted, fileInfo.Mode().Perm()); err != nil {
				fmt.Printf("[ERROR] 書き込み失敗: %s (%v)\n", path, err)
				errorCount++
				return nil
			}
			convertedCount++
			fmt.Printf("[CONVERTED] %s (検出: %s -> CRLF)\n", path, detectedTypes)
		}

		return nil
	})

	if err != nil {
		fmt.Printf("走査中に致命的なエラーが発生しました: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n--- 完了サマリー ---")
	fmt.Printf("スキャンしたファイル数: %d\n", scannedCount)
	if *dryRun {
		fmt.Printf("変換対象ファイル数:     %d\n", targetCount)
	} else {
		fmt.Printf("変換完了ファイル数:     %d\n", convertedCount)
	}
	if errorCount > 0 {
		fmt.Printf("エラー発生数:           %d\n", errorCount)
	}
}

// isBinary はデータがバイナリファイルかどうかを簡易判定します
func isBinary(data []byte) bool {
	// 先頭8KB以内にNULLバイトが含まれていればバイナリとみなす
	checkLen := len(data)
	if checkLen > 8192 {
		checkLen = 8192
	}
	if bytes.IndexByte(data[:checkLen], 0) != -1 {
		return true
	}
	// UTF-8として妥当でない場合もバイナリ（または非UTF-8テキスト）として保護
	if !utf8.Valid(data) {
		return true
	}
	return false
}

// convertToCRLF は単独の LF および CR を CRLF に変換します。
// すでに CRLF になっている箇所は二重変換しません。
func convertToCRLF(data []byte) (result []byte, hasStandaloneLF bool, hasStandaloneCR bool) {
	// すべて CRLF に置換された場合の最大サイズを事前確保
	buf := make([]byte, 0, len(data)+bytes.Count(data, []byte{'\n'}))

	for i := 0; i < len(data); i++ {
		switch data[i] {
		case '\r':
			if i+1 < len(data) && data[i+1] == '\n' {
				// すでに CRLF の場合はそのまま維持して次の '\n' をスキップ
				buf = append(buf, '\r', '\n')
				i++
			} else {
				// 単独の CR を検出 -> CRLF に変換
				hasStandaloneCR = true
				buf = append(buf, '\r', '\n')
			}
		case '\n':
			// ここに来る '\n' は直前が '\r' ではない単独の LF -> CRLF に変換
			hasStandaloneLF = true
			buf = append(buf, '\r', '\n')
		default:
			buf = append(buf, data[i])
		}
	}

	return buf, hasStandaloneLF, hasStandaloneCR
}

func formatDetectedTypes(hasLF, hasCR bool) string {
	switch {
	case hasLF && hasCR:
		return "LF, CR 混在"
	case hasLF:
		return "LF"
	case hasCR:
		return "CR"
	default:
		return ""
	}
}
