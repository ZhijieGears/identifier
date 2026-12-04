# identifier

校验并解析各类编号与代码。每个操作收一批值（最多 1000 个），按顺序给出每个值的结果：`valid`、发现的问题 `problems`、规范形式 `normalized`，以及值里编码的各部分。值不合法是正常的结果，不是错误；错误只用于整个请求无法处理的情况。

- 契约：[`contract/openapi.yaml`](contract/openapi.yaml)；清单：[`gear.yaml`](gear.yaml)。
- 各语言的实现都要通过的用例：[`tests/cases/`](tests/cases/)。
- Go：`github.com/ZhijieGears/identifier`；`identifier.New()` 实现生成的 `gen.Handler`，launchpad 在进程内直接调，远程调用用 `gen.Client`，签名相同。
- 单独运行：`gear-identifier serve --socket PATH` 或 `--port N`；`/healthz`、`/manifest` 与 `Gear-Timeout` 头来自 [gearkit](https://github.com/ZhijieGears/gearkit)。

不用模型、数据包、基础服务或别的 Gear。身份证的地区只查到省级（前两位）；六位的区划码每年都变，项目需要时做成数据包。

每个功能做到了哪一步、比过哪些候选、选了哪个：[`candidates.yaml`](candidates.yaml)。

## 候选与选择

每个候选先跑共用的用例，只有全部用例都对的才有资格；合格的里面比实测的耗时。

- IBAN 用 `jbub/banking`：三个候选都对，它快 8–12 倍且不分配内存。
- 身份证号、统一社会信用代码、银行卡号用自己的代码：现成的库在一部分用例上判错（不查出生日期与地区、不查其中的组织机构代码、接受空值），唯一全对的 `guanguans/id-validator` 每次调用都重新加载区划表，慢约 500 倍。
- SWIFT BIC 自己查结构，国家代码表用 `mavolin/standards`：两个库各有判错。
- 组织机构代码、VIN、集装箱号没有 Go 库，自己写。

测量：Go 1.27.2，Intel i5-12450H，Linux 7.0，性能电源模式；`bench/run.sh` 每轮 6 次，连跑两轮。同一份代码一轮之内相差 1–16%，两轮之间最多差 22%，相差不到约四分之一的不算证据。自己的代码要构造完整的结果，库只给出对错，所以两者的耗时不能直接比。每批只要几微秒，远小于外面那次 HTTP 调用，不打算重写。原始输出在 [`bench/results/`](bench/results/)，对比程序在 [`bench/compare/`](bench/compare/)（单独的模块，候选库不进这个 Gear 的依赖）。

候选库出了新版本或有了新的库时复测。

## 版本

发布打 `vX.Y.Z` 标签。契约按语义化版本：契约有破坏性改动就升主版本。

## 许可证

Apache-2.0。
