# ChatworkHistoryManager

Chatwork のメッセージ履歴を API で取得し、ローカルへ差分保存しつつ、テキスト/HTML に出力するためのツールです。取得時のレスポンスは日時付き `json` としても保存し、後続のバックアップ時にそれらを再読込して履歴を補完します。

## 前提

- Go 1.22+（`go version`）
- Chatwork の API トークン（環境変数で渡します）

## 環境変数

- `CHATWORK_API_TOKEN` または `CHATWORK_TOKEN`: Chatwork API トークン

## dotenv（推奨）

毎回シェルに `export` しなくてよいように、このツールは起動時に `.env` / `.env.local` を読み込みます（既に設定されている環境変数は上書きしません）。

例（`.env`）:
```env
CHATWORK_API_TOKEN=xxxxxxxxxxxxxxxxxxxxxxxx
```

## 使い方

### 1) ルーム一覧を取得

```sh
go run ./cmd/cwbackup rooms --out data
```

### 2) 特定ルームをバックアップ（JSON保存 + テキスト/HTML出力）

```sh
go run ./cmd/cwbackup backup --room 123456 --out data --export
```

### 3) 全ルームをバックアップ（ルーム一覧を先に取得してから）

```sh
go run ./cmd/cwbackup backup --all --out data --export
```

## 出力

- `data/rooms/<room_id>/messages.json` : ルームのメッセージ（マージ済みの正規化データ）
- `data/rooms/<room_id>/messages-<timestamp>.json` : 取得日時ごとのスナップショット
- `data/rooms/<room_id>/messages.txt` : テキスト出力
- `data/rooms/<room_id>/index.html` : HTML 出力
- `data/rooms.json` : ルーム一覧

## export の既定値

`backup` は既定で `--export=true` です（`messages.txt` と `index.html` を毎回生成します）。不要な場合は `--export=false` を指定してください。

## 注意

- このツールは `.env` 等の認証情報ファイルを作成しません（必要なら手元で作成してください）。リポジトリにはコミットしないでください。
- API の制限や仕様は Chatwork 側の変更により影響を受ける可能性があります。
