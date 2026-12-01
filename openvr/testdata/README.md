# testdata

- `abi.c`: `TestABI` がビルドして呼び出すヘルパーライブラリ。
- `layout_windows.txt` / `layout_linux.txt`: `openvr.h` の全構造体のサイズ (`S 名前 サイズ`) と
  メンバーのオフセット (`F 名前 メンバー オフセット`)。`TestStructLayout` / `TestPackedLayout` が
  Go 側のレイアウトと比較する。

## レイアウト参照の再生成

64-bit の g++ が必要 (リポジトリのルートで実行)。

```
go run ./internal/gen -json ref/openvr/headers/openvr_api.json -out openvr -layoutc layout.cpp

g++ -std=c++17 -Wno-invalid-offsetof -I ref/openvr/headers layout.cpp -o layout
./layout > openvr/testdata/layout_windows.txt

g++ -std=c++17 -Wno-invalid-offsetof -D__linux__ -I ref/openvr/headers layout.cpp -o layout
./layout > openvr/testdata/layout_linux.txt
```

`openvr.h` の構造体は固定幅の型だけを使うので、x86-64 ではレイアウトの違いは
`#if defined(__linux__) || defined(__APPLE__)` で囲まれた `#pragma pack(4)` だけになる。
そのため Linux 用の参照も `-D__linux__` を付けて同じコンパイラで作っている
(Linux 上の g++ 16 / clang++ で `-D__linux__` なしでビルドして、同じ結果になることを確認済み)。
