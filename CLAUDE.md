# CLAUDE.md

プロジェクトの説明と作業ルールは AGENTS.md にまとめている。必ず読むこと。

@AGENTS.md

## Claude Code 向けの補足

- 応答とコード内コメント以外の説明は日本語で書く。
- シェルは PowerShell。環境変数は `$env:GOOS = 'linux'` のように設定し、終わったら `$null` に戻す。
- g++ / gcc は `D:\Program\w64devkit\bin` にある (レイアウト参照の生成と `TestABI` 用)。
- 一時ファイル (`layout.cpp` やビルドした exe) はリポジトリ内に置かず、スクラッチ用ディレクトリを使う。
