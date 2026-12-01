# dummy-log-generator

## このツールの目的
このツールは、定期的にダミーのログを出力するツールです。
New RelicのInfrastructureエージェントを用いて、ログの転送を行い、その際に、
- 任意の属性を追加すること
- New Relicでログを受け取った際にパーシングすること
を検証することを学習するために作成しました。

コードを改変して、さまざまな検証に活用して下さい。

## ツールを利用するための事前準備と実行例
### Ubuntu26.04の例

```sh
sudo apt update
sudo apt install -y golang

git clone https://github.com/khara-NewRelic/dummy-log-generator.git
cd dummy-log-generator

go build main.go
./main ./test.log
```
