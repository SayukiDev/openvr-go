# Todo

実機が必要、または今は判断・検証できない項目。`review_report.md` の指摘番号を併記している。

## Linux 実機が必要

Linux (amd64, SteamVR 2.19.6) で確認済み: `go test ./openvr` (レイアウト・ABI・変換)、`TestFnTableSlots`、
`TestUtility` / `TestInitError` (SDK 2.15.6 と SteamVR 同梱の `libopenvr_api.so`、`CGO_ENABLED=0` / `1`)、
`dlopen` の `RTLD_LOCAL` 化、Linux の g++ / clang++ で作ったレイアウト参照が `layout_linux.txt` と一致すること。
残りは HMD を接続した SteamVR が必要なもの。

- [ ] **HMD 接続状態での実行**: `TestSystem` / `TestOverlay` と `examples/hmdinfo` の `Init` 以降は、
  HMD が未接続 (`VRInitError_Driver_WirelessHmdNotConnected` / `Init_NoServerForBackgroundApp`) のため
  通っていない。SteamVR を HMD 接続状態で起動して `OPENVR_API_PATH=... go test ./openvr -v` と
  `go run ./examples/hmdinfo` を実行する。
- [ ] **`pack(4)` 構造体の実データ確認**: `PollNextEvent` のイベントデータ、`GetControllerState` のボタンと軸、
  `GetFrameTimings` の複数要素、`LoadRenderModel_Async` / `LoadTexture_Async` の頂点・インデックス・
  テクスチャが正しく読めるか。対象は `packed_linux.go`, `rendermodel_linux.go`, `frametiming_linux.go`
  (レイアウトと変換の往復は `TestPackedLayout` / `TestPackedRoundTrip` で確認済み)。
- [ ] **`TestUtility` は vrserver を起動する**: Linux では `VRApplication_Utility` の `Init` が vrserver を
  ヘッドレスで起動し (vrmonitor / vrcompositor は起動しない)、`Shutdown` の数秒後に終了する。
  Windows でも同じかは未確認。「SteamVR を勝手に起動しない」方針に照らして、このテストを別の環境変数で
  有効化する形にするか決める (今は `OPENVR_API_PATH` を設定したときだけ走る)。

## HMD を接続した SteamVR が必要 (Windows)

- [ ] **統合テストの再実行**: レビュー指摘の修正後、`TestSystem` と `TestOverlay` は HMD が見つからず
  スキップされたまま (`TestUtility` は通過)。HMD 接続状態で `go test ./openvr -v` を実行する。
- [ ] **`examples/overlay` は未実行**。実際にオーバーレイが表示されるか確認する。
- [ ] **`GetTransformForOverlayCoordinates`**: 非表示のオーバーレイに対して、エラーなしで平行移動 0 の
  行列が返った。表示中のオーバーレイで正しい値が返るか、非表示時の挙動が仕様かを確認する
  (値渡しの呼び出し規約自体は `TestABI` で確認済み)。
- [ ] **`IVRInput`**: アクションマニフェストを使う経路 (`SetActionManifestPath`, `UpdateActionState`,
  `GetDigitalActionData`, スケルトン系) は一度も呼んでいない。
- [ ] **`IVRCompositor`**: `Submit` / `WaitGetPoses` などシーンアプリ向けの経路は未確認
  (`Texture_t` に渡すグラフィックス API のハンドルが必要)。
- [ ] **レンダーモデル**: `LoadRenderModel_Async` → `Vertices()` / `Indices()`、`LoadTexture_Async` → `Data()`。
- [ ] **slice 化したメソッド (M-4)**: `IVROverlay.SetOverlayIntersectionMask` と
  `IVRInput.GetComponentStateForBinding` は `openvr_api.json` に `array_count` が無いため、
  ジェネレーターの例外表 (`extraArrayCounts`) で slice にした。実機での動作は未確認。

## 仕様の確認が必要

- [ ] **`EVRFirmwareError` の成功値 (H-2)**: `Err()` は `VRFirmwareError_None (0)` と
  `VRFirmwareError_Success (1)` の両方で `nil` を返すようにした。`openvr.h` は `None` が返れば
  更新開始としか書いておらず、`Success` がどの場面で返るかは未確認。
- [ ] **`IVRRuntimeInformation`**: `GetRequestedVulkanInstanceExtensions` / `GetRequestedVulkanDeviceExtensions` は
  `openvr_api.json` に `out_string` が無いため、例外表 (`extraOutStrings`) で `(string, bool)` にした。
  `openvr.h` に戻り値と `unRequiredSize` の説明が無く、「バッファ不足なら `unRequiredSize` に必要サイズが入る」
  と仮定して 1 回だけ再試行している。実ランタイムでは一度も呼んでいない (`VRApplication_RuntimeInformation` での
  `Init` が SteamVR を起動するかも未確認)。
- [ ] **`DriverDebugRequest` (H-1)**: 32KB のバッファで 1 回だけ呼ぶようにした。副作用のある out_string
  メソッドが他にもないか (`outString` の再試行で 2 回呼ばれて困るもの) を SDK 更新時に見直す。
- [ ] **`string` 引数に `NULL` を渡せない**: 空文字列になる。`NULL` と空文字列で意味が変わる API が
  あれば、ジェネレーターに例外を足して `*byte` にする。
- [ ] **スレッド安全性**: `Shutdown` とインターフェース取得はロックで保護しているが、取得済みの
  インターフェースを別スレッドの `Shutdown` と同時に使う場合の保護は無い (C++ と同じ制約)。

## 環境が必要

- [ ] **CI (L-2)**: `.github/workflows/test.yml` (ubuntu / windows で build・vet・test) を追加したが、
  GitHub リポジトリが無いので一度も実行していない。push 後に通るか確認する。
- [ ] **arm64**: windows/arm64 と linux/arm64 はビルドできるが未実行。対応を謳うなら実機か CI で確認し、
  無理ならビルドタグで amd64 に限定する (M-6)。
- [ ] **未使用コードの機械的な検出**: `deadcode` / `staticcheck` は実行できていない (検索での確認のみ)。

## 今後の改善 (急がない)

- [ ] 新しいランタイムのイベントは SDK に無いと名前が出ない (例: SteamVR 2.19 の `EVREventType` 114 は
  SDK 2.18.4 でも `VREvent_Reserved_0114`)。SDK 更新時に再生成する。
- [ ] `outString` (512 バイトで試してから再呼び出し) を使うメソッドは長い文字列で 2 回呼ばれる。
  毎フレーム呼ぶ用途で問題になれば、初期サイズの調整を検討する (M-5)。
