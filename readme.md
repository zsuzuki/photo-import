# photo-import

デジカメ写真を日付ごとに自動でフォルダ分けしつつ取り込むための Go 製ツール。

## 機能

- EXIF 撮影日時に基づくフォルダ分け  
  `dst/YYYY/MM/DD/`
- `--event` でフォルダ名に suffix を付与  
  例: `2025/01/15_BeerFes/IMG_0001.JPG`
- `--eject` でインポート完了後に SD カード自動イジェクト(MacOSのみ)
- EXIF が無い場合はファイルの mtime を使用
- 重複ファイルはスキップ
- 並列コピー
- dry-run モード

## 使い方

```shell
./photo-import --src /Volumes/LEICA\ M9/DCIM/100LEICA --dst ~/Dropbox/Photos --event Test --dry-run
./photo-import --src /Volumes/LEICA\ M9/DCIM/100LEICA --dst ~/Dropbox/Photos --event Test --eject
```
