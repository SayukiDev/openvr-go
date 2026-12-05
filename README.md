# openvr-go

[OpenVR SDK](https://github.com/ValveSoftware/openvr) の Go bindings です。cgo を使わず、
[purego](https://github.com/ebitengine/purego) で `openvr_api.dll` / `libopenvr_api.so` を呼び出します。

- cgo 不要 (`CGO_ENABLED=0` でビルド・クロスビルド可能)
- 全 25 インターフェース・401 メソッド (IVRSystem, IVROverlay, IVRInput, IVRCompositor, ...) を
  `openvr_api.json` から自動生成
- 対応 SDK: OpenVR 2.18.4

| OS | 状態 |
| --- | --- |
| windows/amd64 | 実機 (SteamVR) で動作確認済み |
| linux/amd64 | SteamVR 2.19 で確認 (HMD 接続が必要な経路は未確認) |

64-bit (amd64 / arm64) の Windows と Linux 以外ではコンパイルエラーになります。arm64 は未確認です。
未確認の項目は [Todo.md](Todo.md) にまとめています。

## インストール

```
go get github.com/SayukiDev/openvr-go/openvr
```

このリポジトリに OpenVR SDK (ヘッダー・バイナリ) は含まれていません。
[OpenVR SDK](https://github.com/ValveSoftware/openvr) の `bin/win64/openvr_api.dll`
(Linux は `bin/linux64/libopenvr_api.so`) を別途用意してください。次の順で探します。

1. `openvr.SetLibraryPath(path)` で指定したパス
2. 環境変数 `OPENVR_API_PATH`
3. 実行ファイルと同じディレクトリ
4. OS 標準の検索パス

## 使い方

```go
package main

import (
	"fmt"
	"log"

	"github.com/SayukiDev/openvr-go/openvr"
)

func main() {
	if err := openvr.Init(openvr.VRApplicationBackground); err != nil {
		log.Fatal(err)
	}
	defer openvr.Shutdown()

	sys := openvr.VRSystem()
	var perr openvr.ETrackedPropertyError
	model := sys.GetStringTrackedDeviceProperty(openvr.TrackedDeviceIndexHmd, openvr.PropModelNumberString, &perr)
	fmt.Println(model, perr.Err())

	var ev openvr.VREvent
	for sys.PollNextEvent(&ev) {
		fmt.Println(sys.GetEventTypeNameFromEnum(openvr.EVREventType(ev.EventType)))
	}
}
```

サンプル: [examples/hmdinfo](examples/hmdinfo) (デバイス一覧とイベント)、
[examples/overlay](examples/overlay) (オーバーレイ表示)。

```
go run ./examples/hmdinfo -lib path/to/openvr_api.dll
```

## C API との対応

メソッドは C++ / C API と 1:1 で、名前もそのままです (`vr::VRSystem()->GetProjectionMatrix(...)` →
`openvr.VRSystem().GetProjectionMatrix(...)`)。Go 向けに次の点だけ変えています。

| C | Go |
| --- | --- |
| `const char *` の引数・戻り値 | `string` |
| 文字列を受け取るバッファ + サイズ (`VR_OUT_STRING`) | `string` の戻り値 (バッファ確保は内部で実施) |
| 文字列バッファ + サイズ + 必要サイズの出力引数、戻り値 `bool` (`IVRRuntimeInformation`) | `(string, bool)` の戻り値 |
| ポインタ + 要素数 (`VR_ARRAY_COUNT`) | slice |
| 構造体ポインタ直後の `sizeof` 引数 (`uncbVREvent`, `unActionDataSize` など) | 自動で設定 (引数から削除) |
| その他の出力ポインタ | `*T` のまま |
| エラー enum (`EVRInitError`, `EVROverlayError`, ...) | `error` を実装。`Err()` で成功値を `nil` に変換 |
| 文字列を返すメソッドがエラーを返したとき | 文字列は空 |
| union (`VREvent_Data_t`) | `ev.Data.Controller()`, `ev.Data.Overlay()` などのアクセサ |
| C++ の継承 (`VRTextureWithPose_t : Texture_t`) | 構造体の埋め込み |

命名は Go の慣習に寄せています。

- 型: `TrackedDevicePose_t` → `TrackedDevicePose`、`Compositor_FrameTiming` → `CompositorFrameTiming`
- フィールド: ハンガリアン記法の接頭辞を除去 (`bPoseIsValid` → `PoseIsValid`、`m_nSize` → `Size`)
- enum 値・定数: アンダースコアを除去 (`Prop_ModelNumber_String` → `PropModelNumberString`、
  `k_unMaxTrackedDeviceCount` → `MaxTrackedDeviceCount`、`k_EButton_System` → `ButtonSystem`)
- 名前の衝突を避けたもの: `VREvent_Mouse_t` などイベントデータ構造体は `VREventMouseData`、
  `VROverlayView_t` は `VROverlayViewInfo`

注意点:

- `string` 引数に `NULL` は渡せません (空文字列になります)。
- `IVRDebug.DriverDebugRequest` はリクエストを 1 回だけ送り、応答は最大 32KB (`MaxDriverDebugResponseSize`) です。
- `RenderModel_t` / `RenderModel_TextureMap_t` はランタイム所有メモリへのポインタで返るため、
  フィールドではなく `Vertices()`, `Indices()`, `Data()` などのメソッドで読みます。
- `Compositor_FrameTiming` の `Size` には `openvr.CompositorFrameTimingSize` を設定してください
  (Linux では `unsafe.Sizeof` と一致しません)。
- OpenVR は基本的にスレッドセーフではありません。C++ と同じ制約がそのまま当てはまります。

## 開発

ビルドとテストは SDK なしで動きます。コードの再生成と一部のテストには SDK が必要なので、
`ref/openvr` に置いてください (`ref/` は `.gitignore` 済みで、リポジトリには含めません)。

```
git clone https://github.com/ValveSoftware/openvr ref/openvr
```

```
go generate ./openvr     # ref/openvr の openvr_api.json から zz_*.go を再生成
go test ./...            # レイアウト・関数テーブル順・シグネチャ・呼び出し規約・ジェネレーターのテスト
```

実ランタイムを使う統合テストは `OPENVR_API_PATH` を設定すると有効になります
(SteamVR が起動していないと一部はスキップされます)。

```
OPENVR_API_PATH=/abs/path/to/openvr_api.dll go test ./openvr -v
```

テストの内容:

- `TestStructLayout` / `TestPackedLayout`: 生成した全構造体のサイズとオフセットを、`openvr.h` を
  C++ コンパイラに通した結果 (`openvr/testdata/layout_*.txt`) と比較。
- `TestFnTableSlots`: 関数テーブルのスロット順を `openvr_capi.h` と比較 (`ref/openvr` が無ければスキップ)。
- `TestBindAll`: 全メソッドのシグネチャを purego に登録できることを確認。
- `TestABI`: `testdata/abi.c` を gcc でビルドし、構造体・float の値渡し/戻りを確認 (gcc が無ければスキップ)。

SDK を更新するときは `ref/openvr` を差し替えて `go generate` し、
[openvr/testdata/README.md](openvr/testdata/README.md) の手順でレイアウト参照を作り直します。

## ライセンス

Copyright (C) 2026 SayukiDev

GNU Affero General Public License v3.0 (AGPL-3.0-only) です。全文は [LICENSE](LICENSE) を参照してください。

第三者のソフトウェア:

- `openvr/zz_*.go` は OpenVR SDK の `openvr_api.json` から生成したものです。OpenVR SDK は
  Valve Corporation の BSD 3-Clause ライセンスで配布されています
  (Copyright (c) 2015, Valve Corporation)。SDK 本体はこのリポジトリに含まれていません。
- [purego](https://github.com/ebitengine/purego) は Apache License 2.0 です。
