# to-crlf

* 指定したディレクトリ以下のUTF8テキストファイルの改行コードをCR+LFに統一する
* Windowsコマンドラインツール
* Go言語製

## 使用方法

```bat
Usage: to-crlf target-directory [options]
options:
  -dry-run // 実際の変換処理はおこなわず情報のみ表示する
```

## 機能

* UTF8でなければ無視する

## 開発環境・ツール

* Windows11
* go.exe // [Go言語公式](https://go.dev/)
* make.exe // [GnuWin32](https://gnuwin32.sourceforge.net/)
* rm.exe // [Git for Windows](https://gitforwindows.org/)
* cp.exe // [Git for Windows](https://gitforwindows.org/)

## ライセンスと免責事項

* 本プログラムは著作権フリー（パブリック・ドメイン）です。
* 商用・非商用問わず、複製・改変・再配布など自由です。クレジット表記も不要です。
* 本プログラム使用によって生じたトラブルや損害等について、作者は一切の責任を負いません。
