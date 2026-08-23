# ChatworkHistoryManager

Chatwork のメッセージ履歴を API で取得し、ローカルへ差分保存しつつ、テキスト/HTML に出力するためのツールです。取得時のレスポンスは日時付き `json` としても保存し、後続のバックアップ時にそれらを再読込して履歴を補完します。

## 取得できる履歴の範囲

Chatwork API のメッセージ一覧は、1ルームにつき最新100件までです。ページングや過去方向への取得手段はないため、このツールを初めて実行する時点ですでに100件より古いメッセージを、APIから遡って取得することはできません。

- 初回実行: 各ルームの取得可能な最新メッセージを保存
- 2回目以降: 既存データと取得データを `message_id` でマージし、ローカルの履歴を保持
- 推奨運用: 1ルームで100件を超える投稿が発生する前に、cron等で定期実行

既存の過去ログを含む完全なバックアップが必要な場合は、プロフェッショナルプラン（旧エンタープライズプラン）の管理者向け「チャットログ・エクスポート」を利用してください。

- [API: チャットのメッセージ一覧を取得する](https://developer.chatwork.com/reference/get-rooms-room_id-messages)
- [APIで全メッセージの取り込みはできますか？](https://help.chatwork.com/hc/ja/articles/900002210763-API%E3%81%A7%E5%85%A8%E3%83%A1%E3%83%83%E3%82%BB%E3%83%BC%E3%82%B8%E3%81%AE%E5%8F%96%E3%82%8A%E8%BE%BC%E3%81%BF%E3%81%AF%E3%81%A7%E3%81%8D%E3%81%BE%E3%81%99%E3%81%8B)
- [チャットログ・エクスポート機能について](https://help.chatwork.com/hc/ja/articles/900004201383-%E3%83%81%E3%83%A3%E3%83%83%E3%83%88%E3%83%AD%E3%82%B0-%E3%82%A8%E3%82%AF%E3%82%B9%E3%83%9D%E3%83%BC%E3%83%88%E6%A9%9F%E8%83%BD%E3%81%AB%E3%81%A4%E3%81%84%E3%81%A6)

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

### 3) 全ルームをバックアップ

```sh
go run ./cmd/cwbackup backup --all --out data --export
```

`backup --all` は実行時にルーム一覧を更新して `rooms.json` に保存します。APIエラーで更新できなかった場合は、既存の `rooms.json` を利用します。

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
- APIのプラン制限がレスポンスに含まれる場合や、1回の取得が上限の100件に達した場合は、標準エラー出力に警告します。
