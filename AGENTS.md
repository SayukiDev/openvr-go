# openvr-go

OpenVR SDK の Go bindings。cgo を使わず purego で `openvr_api.dll` / `libopenvr_api.so` を呼ぶ。
module path は `github.com/SayukiDev/openvr-go`、公開パッケージは `openvr/` のみ。

ライセンスは AGPL-3.0-only (`LICENSE`)。依存を追加するときは AGPLv3 と両立するライセンスか確認する。

## OpenVR SDK はリポジトリに含めない

- SDK (ヘッダー、`openvr_api.json`、バイナリ) は `ref/openvr/` に各自で置く。`ref/` は `.gitignore` 済み。
  `git clone https://github.com/ValveSoftware/openvr ref/openvr`
- `ref/` 以下のファイルをコミットしたり、他の場所へコピーしたり、`go:embed` で埋め込んだりしない。
  ネイティブライブラリは実行時に外部ファイルとして読み込む方針。
- `ref/` は読み取り専用の参照として扱い、編集しない。
- SDK が無くても `go build ./...` と `go test ./...` は通る (生成済みコードと `openvr/testdata` を使う。
  SDK が必要なテストはスキップされる)。SDK が必要なのは再生成と統合テストだけ。

## 構成

- `internal/gen/` — `openvr_api.json` から `openvr/zz_*.go` を生成するジェネレーター。
- `openvr/zz_*.go` — 生成物。**手で編集しない**。直すときはジェネレーターを直して再生成する。
- `openvr/` のそれ以外 — 手書き: ライブラリ読み込みと `Init` (`lib*.go`)、文字列ヘルパー (`strings.go`)、
  OS でレイアウトが違う構造体の処理 (`packed_*.go`, `rendermodel*.go`, `frametiming_*.go`)。
- `openvr/testdata/` — レイアウト参照と ABI テスト用 C ソース。再生成手順は `openvr/testdata/README.md`。
- `examples/` — `hmdinfo`, `overlay`。

## コマンド

```
go generate ./openvr          # 再生成 (ref/openvr が必要)
go build ./... && go vet ./...
go test ./...
GOOS=linux CGO_ENABLED=0 go vet ./...   # Linux 側も必ず確認する
```

統合テストは `OPENVR_API_PATH` に `openvr_api.dll` の絶対パスを設定すると有効になる。
`TestSystem` / `TestOverlay` は SteamVR が HMD 接続状態で起動しているときだけ走る。
SteamVR を勝手に起動するコード (`VRApplication_Scene` / `Overlay` での `Init`) をテストに入れない。

## 守ること

- **cgo を使わない**。`import "C"` を追加しない。C コンパイラはテスト (`TestABI`) と
  レイアウト参照の生成にだけ使い、無ければスキップされるようにする。
- **対応 OS は windows と linux**。OS 依存コードは `_linux.go` と `//go:build !linux` (`_other.go`) の
  組で書く。片方だけ変更しない。
- **構造体レイアウトは `openvr.h` が正**。`openvr_capi.h` と `openvr_api.json` には
  `#pragma pack` と C++ の基底クラスの情報が欠けている。
  - Linux で `pack(4)` になる構造体: `VREvent_t`, `VRControllerState_t`, `RenderModel_t`,
    `RenderModel_TextureMap_t`, `Compositor_FrameTiming`。
  - 基底クラスは `internal/gen/main.go` の `structParents` に手で列挙している。
  - 構造体やジェネレーターを変えたら `TestStructLayout` / `TestPackedLayout` を通す。
- **purego の制約**: 値渡しの構造体に多次元配列は使えない (ジェネレーターが `abiXxx` 型に置き換える)。
  新しいシグネチャは `TestBindAll` が検証する。
- **命名規則を変えない** (公開 API の互換性が壊れる): 型は `_t` を除いた CamelCase、フィールドと引数は
  ハンガリアン接頭辞を除去、enum 値と定数はアンダースコアを除去。識別子が衝突するとジェネレーターが
  エラーで止まるので、`internal/gen/model.go` の `typeName` に例外を足して解決する。
- **対応アーキテクチャは 64-bit のみ** (amd64 / arm64)。それ以外は `unsupported_*.go` でコンパイルエラーにしている。
- `openvr_api.json` の注釈が足りないメソッドは `internal/gen/main.go` の例外表で補う:
  `extraArrayCounts` (slice 化)、`extraSizeParams` (`sizeof` 引数)、`extraOutStrings`
  (`out_string` 注釈が無く、必要サイズを別の出力引数で返す文字列取得)、`singleCallStrings`
  (副作用があり 1 回しか呼べない文字列取得)、`extraSuccess` (0 以外の成功値)、`customMethods` (手書き)。
- 生成ラッパーの整形ルール (`string` 化、slice 化、`sizeof` 引数の自動設定) は README の対応表と
  一致させる。ルールを変えたら README も更新する。

## SDK を更新するとき

1. `ref/openvr` を新しいバージョンにする。
2. `go generate ./openvr`。衝突や未知の型でジェネレーターが止まったら対処する。
3. `openvr/testdata/README.md` の手順でレイアウト参照を作り直す。
4. `go test ./openvr` (Windows) と Linux 向けの `go vet`。新しい基底クラスや `pack` があれば
   レイアウトテストが失敗するので、`structParents` / `packedStructs` を更新する。
5. README の対応 SDK バージョンを更新する。

## 未検証の事項

`Todo.md` にまとめている (Linux 実機、HMD が必要な確認、仕様の確認待ちなど)。該当箇所を触るときは先に読み、
確認できた項目はチェックを付けるか削除する。
