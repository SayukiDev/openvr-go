# Todo

実機が必要、または今は判断・検証できない項目。`review_report.md` の指摘番号を併記している。

## Linux 実機が必要

- [ ] **Linux で一度も実行していない**。`go test ./openvr` (レイアウト・ABI・変換のテスト) を Linux で通し、
  SteamVR for Linux に対して `OPENVR_API_PATH=... go test ./openvr -v` と `examples/hmdinfo` を動かす。
  対象は `packed_linux.go`, `rendermodel_linux.go`, `frametiming_linux.go`, `lib_linux.go`。
- [ ] **`dlopen` のフラグ (M-3)**: 現在は `RTLD_NOW | RTLD_GLOBAL` (`openvr/lib_linux.go`)。
  他のネイティブライブラリとのシンボル衝突を避けるには `RTLD_LOCAL` が望ましいが、
  `libopenvr_api.so` が `vrclient.so` を読み込むときに `RTLD_GLOBAL` が必要かどうかを確認できていない。
  実機で `RTLD_LOCAL` に変えて `Init` と各インターフェースが動くか確かめてから切り替える。
- [ ] **レイアウト参照の再確認**: `openvr/testdata/layout_linux.txt` は Windows 上の g++ に `-D__linux__` を
  付けて作ったもの。Linux の g++ で `openvr/testdata/README.md` の手順を実行し、同じ内容になるか確認する。
- [ ] **`pack(4)` 構造体の実データ確認**: `PollNextEvent` のイベントデータ、`GetControllerState` のボタンと軸、
  `GetFrameTimings` の複数要素、`LoadRenderModel_Async` / `LoadTexture_Async` の頂点・インデックス・
  テクスチャが正しく読めるか。
- [ ] **値渡しの構造体 (System V ABI)**: `TestABI` を Linux で実行する。`HmdColor_t` や `HmdRect2_t` が
  XMM レジスタで渡る経路は Windows では通らない。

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
- [ ] **`DriverDebugRequest` (H-1)**: 32KB のバッファで 1 回だけ呼ぶようにした。副作用のある out_string
  メソッドが他にもないか (`outString` の再試行で 2 回呼ばれて困るもの) を SDK 更新時に見直す。
- [ ] **`string` 引数に `NULL` を渡せない**: 空文字列になる。`NULL` と空文字列で意味が変わる API が
  あれば、ジェネレーターに例外を足して `*byte` にする。
- [ ] **スレッド安全性**: `Shutdown` とインターフェース取得はロックで保護しているが、取得済みの
  インターフェースを別スレッドの `Shutdown` と同時に使う場合の保護は無い (C++ と同じ制約)。

## 環境が必要

- [ ] **CI (L-2)**: `.github/workflows/test.yml` (ubuntu / windows で build・vet・test) を追加したが、
  GitHub リポジトリが無いので一度も実行していない。push 後に通るか確認する。
  Linux ジョブが通れば上の「Linux で一度も実行していない」のうち SteamVR 不要の部分は解消する。
- [ ] **arm64**: windows/arm64 と linux/arm64 はビルドできるが未実行。対応を謳うなら実機か CI で確認し、
  無理ならビルドタグで amd64 に限定する (M-6)。
- [ ] **未使用コードの機械的な検出**: `deadcode` / `staticcheck` は実行できていない (検索での確認のみ)。

## 今後の改善 (急がない)

- [ ] 新しいランタイムのイベント (例: SteamVR 2.19 の `EVREventType` 114) は SDK 2.15.6 に無いので
  名前が出ない。SDK 更新時に再生成する。
- [ ] `outString` (512 バイトで試してから再呼び出し) を使うメソッドは長い文字列で 2 回呼ばれる。
  毎フレーム呼ぶ用途で問題になれば、初期サイズの調整を検討する (M-5)。
