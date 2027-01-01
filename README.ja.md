# rcp

TCP 接続 1 回につき 1 ファイルを転送します。対話端末でバッファ付き転送を行うと、読み書きの速度とバッファの使用量が表示されます。

![転送ダッシュボード](./screenshot.png)

[リリースページ](https://github.com/masahide/rcp/releases)から実行ファイルを取得できます。ソースアーカイブを展開してビルドする場合は、Go 1.27.5 以降で `go build -buildvcs=false .` を実行します。

## ファイルを転送する

受信側で実行します。

```sh
rcp listen -l :1987 -o received.bin
```

送信側では、例の IP アドレスを受信側のアドレスに置き換えて実行します。

```sh
rcp send -d 192.0.2.1:1987 -i source.bin
```

受信側は 1 回の接続で終了します。転送は認証や暗号化のない TCP 通信なので、信頼できるネットワークで使用してください。

## 転送速度を測る

受信データを破棄し、送信側から 100 MiB のゼロデータを送ります。

```sh
rcp listen -l :1987 --dummyOutput
rcp send -d 192.0.2.1:1987 --dummyInput 100MB
```

`--dummyInput` には正のバイト数を指定します。K、M、G、T、P は 1024 の累乗で、末尾の B は省略できます。バッファは `--bufSize` と `--maxBufNum` で調整できます。読み書きを並行させない場合は `-s`（`--singlThread`）を指定します。全オプションは `rcp send --help` または `rcp listen --help` で確認できます。

## 設定ファイル

`--config path.yaml` で設定ファイルを指定できます。既定は `$HOME/.rcp.yaml` です。設定キーには長い形式のフラグ名を使います。

```yaml
bufSize: 1048576
maxBufNum: 8
```

設定はコマンドラインのフラグ、`RCP_` で始まる環境変数（例は `RCP_BUFSIZE`）、設定ファイルの順に優先されます。
