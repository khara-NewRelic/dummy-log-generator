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
### New Relic Infrastructureエージェント側の設定
New Relicプラットフォームにログインし、Guided Installを実行する

```sh
sudo vi /etc/newrelic-infra/logging.d/logging.yml
```

以下を追加する
  - name: logging-test.log
    file: /home/ubuntu/test.log


このログ生成ツールを起動させている状況で、どのようなログがNew Relic上に転送されるかを確認する
表示されているログを選択し、右からログを構造化した詳細を確認する
```
- message属性の表示はどうなっているか？
- filePath属性の表示はどうなっているか？
- logtype属性は存在しているか？
- my.hoge属性は存在しているか？
```

再度、以下を実施し、
```sh
sudo vi /etc/newrelic-infra/logging.d/logging.yml
```

以下を追加する
```
  - name: logging-test.log
    file: /home/ubuntu/test.log
    attributes:
        logtype: test.log
        my.hoge: testing1
        my.gonyo: testing2
```

- logtype属性は存在していますか？どんな値が設定されているか？
- my.hoge属性は存在しているか？どんな値が設定されているか？
- my.gonyo属性は存在してるか？どんな値が設定されているか？

