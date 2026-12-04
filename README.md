# identifier

校验并解析各类编号与代码。每个操作收一批值（最多 1000 个），按顺序给出每个值的结果：`valid`、发现的问题 `problems`、规范形式 `normalized`，以及值里编码的各部分。值不合法是正常的结果，不是错误；错误只用于整个请求无法处理的情况。`problems` 的取值随号码的种类增多，调用方遇到不认识的值，按“因别的原因不合法”处理。

- 契约：[`contract/openapi.yaml`](contract/openapi.yaml)；清单：[`gear.yaml`](gear.yaml)。
- 各语言的实现都要通过的用例：[`tests/cases/`](tests/cases/)。
- Go：`github.com/ZhijieGears/identifier`；`identifier.New()` 实现生成的 `gen.Handler`，launchpad 在进程内直接调，远程调用用 `gen.Client`，签名相同。
- 单独运行：`gear-identifier serve --socket PATH` 或 `--port N`；`/healthz`、`/manifest` 与 `Gear-Timeout` 头来自 [gearkit](https://github.com/ZhijieGears/gearkit)。

按国家的号码（个人身份号码、企业与税务登记号、车牌号）在请求里带 `country`（ISO 3166-1 两位代码），现在支持中国（CN）与西班牙（ES），别的国家等项目要用时再加。

不用模型、数据包、基础服务或别的 Gear。中国身份证的地区只查到省级（前两位）；六位的区划码每年都变，项目需要时做成数据包。

车牌号只查格式，不查号码是否发过：
- 中国照 GA 36-2018 与 2026 年的第 2 号修改单（小型新能源号牌加了 P 至 T 与 L 至 N 开头的序号）；发牌机关只查是一个字母，不对照附录 A 的表，各省启用了哪些字母常有变动。使馆、领馆号牌不在内。
- 西班牙照《车辆总条例》附件十八：现行的全国格式、带类型字母的各类号牌，以及 2000 年以前发的、现在仍在路上的省份号牌；外交与国家机关号牌不在内。

每个功能做到了哪一步、依据哪些标准与法规、比过哪些候选、选了哪个：[`candidates.yaml`](candidates.yaml)。

## 性能目标

服务的需求：launchpad 在同一进程里调，用在表单校验与成批导入上，一次请求最多 1000 个值，要求与界面的一次往返相比可以忽略。

- 每个值的耗时 1 µs 以内（机读区 2 µs 以内），一次 1000 个值的请求 1 ms 以内；
- 每个值分配的内存 1 KiB 以内；
- 整个包的常驻内存 256 KiB 以内（随国家与功能增多再定）。

怎样量与上一次的结果见下一节；现在全部达到（每个值不到 0.25 µs，机读区不到 1 µs）。

## 候选与选择

每个候选先跑共用的用例，只有全部用例都对的才有资格；合格的里面比实测的耗时、CPU、分配与常驻内存。每个候选都从写出来的原始值开始计时：库的那一份包括 Gear 调它之前要做的规范化（大写、去空格与分隔符），自己的代码还要构造完整的结果。各项读数在 [`candidates.yaml`](candidates.yaml)，Gear 页面按它画出对比。

- IBAN 用 `jbub/banking`：三个候选都对，它快约 3 倍，常驻内存也最少。
- 中国身份证号、统一社会信用代码、银行卡号用自己的代码：现成的库在一部分用例上判错（不查出生日期与地区、不查其中的组织机构代码、接受空值）；唯一全对的 `guanguans/id-validator` 每次调用都重新加载区划表，慢约 1200 倍。
- 西班牙 DNI、NIE 与 NIF 用自己的代码：`criptalia/spanish_dni_validator` 的 DNI 与 NIE 全对，但用正则匹配，慢约 4 倍；NIF 上它对 K、L、M 号码用法人号码的算法，与参照 python-stdnum 不同。法规（Orden EHA/451/2008、RD 1065/2007）只规定号码的组成：K、L、M 号码以一个字母作校验字符，法人号码以“一个校验字符”结尾，都不给算法，也不规定法人号码用数字还是字母；所以 K、L、M 照 python-stdnum 按 DNI 的模 23 算，法人号码的数字与字母两种写法都收，用例不覆盖有争议的写法。
- ISBN 用自己的代码：另一个全对的 `skowalak/isbn` 慢约 2 倍；其余的把别的 EAN-13 当作 ISBN，或不认 979 开头的 ISBN。
- ISIN 用自己的代码：`robfordww/finident` 不查国家代码、慢约 1.4 倍，`cmdscale.com/corfin` 慢约 2.7 倍。
- 机读区（MRZ）用自己的代码：`gmrtd/gmrtd` 的 mrz 把签证当成 TD2、TD3 判错，不查日期、国家代码与字符，慢约 4 倍，每个值分配约 7 KiB。ICAO 9303 允许的长证件号（TD1、TD2 接在可选数据里）与部分未知的出生日期（用 `<` 填）照原文处理；参照的 Python 库 mrz 0.6.2 不支持这两种，用例说明里写明。
- LEI 用自己的代码：`trisacrypto/lei` 也全对，耗时相当，用它要多一个依赖；`robfordww/finident` 还要求第 5、6 位是 00，ISO 17442-1:2020 已经取消了这一条。
- IMEI 自己写，用卡号校验的 Luhn；`osamingo/checkdigit` 只有 Luhn，不认 IMEISV。
- SWIFT BIC 自己查结构，国家代码表用 `mavolin/standards`：两个库各有判错。
- 港澳台居民居住证、组织机构代码、VIN、集装箱号、运单号、车牌号没有可用的 Go 库，自己写；`unicod3/kargo` 是 GPL-3.0，不能用在 Apache-2.0 的 Gear 里。

测量：Go 1.27.2，Intel i5-12450H，Linux 7.0，性能电源模式；`bench/run.sh` 每轮把每个候选跑 5 次取中位数，连跑两轮。只测改动影响到的部分（`bench/run.sh <输出> <部分名>…`），对比程序、Go 或依赖变了才全部重测，照 launchpad 的“只跑受影响的”；每次测量的原始输出在 `bench/results/` 下自己的目录里，`bench/summary bench/results` 对每个部分取最近一次测到它的读数。每个候选取 5 次的中位数，两轮的中位数之间最多差 20%，相差不到约四分之一的不算证据；单次读数在一轮之内最多相差 47%，是测量期间机器上别的程序短暂占用 CPU 时的个别读数，中位数不受它影响。常驻内存由 `bench/footprint/` 里每个候选单独的程序量：跑完全部用例、回收之后比只引入契约类型的基线多占的堆，同一程序两轮相差最多约 6 KiB。自己的代码是一个包，各部分的常驻内存都是整个包的：约 64 KiB 是 `mavolin/standards` 的国家代码表、约 17 KiB 是 `jbub/banking` 的各国 IBAN 规则，都在引入时建好；自己的表（区划、省份、证件国家代码等）合计不到 7 KiB（堆剖析 `bench/heapprof`，输出在 `bench/results/2026-12-04-heap/`），不值得改成用到才建；并且要构造完整的结果，库只给出对错，所以自己的代码比只算校验位的库慢；每个值都不到 0.25 µs（机读区不到 1 µs），远小于外面那次 HTTP 调用，不打算重写。这些检查只用 CPU，没有 GPU 的读数。原始输出在 [`bench/results/`](bench/results/)，对比程序在 [`bench/compare/`](bench/compare/)（单独的模块，候选库不进这个 Gear 的依赖）。

## 语言与调用方式

用中国居民身份证的检查比了 Go 与 Rust，以及 launchpad 调用它的各种方式。Rust 版本与对比程序没有选中，留在标签 [`tried/rust`](https://github.com/ZhijieGears/identifier/tree/tried/rust/bench/lang)（`bench/lang/run.sh` 跑一轮，复测时检出这个标签）；原始输出在 `bench/results/2026-12-04-lang/`，Rust 经 cgo 与 WASM 作为候选的两轮在 `bench/results/2026-12-04-rust/`。13 条路径先在 17 个中国用例上逐个比对，结果全部相同，再计时；每条路径每种批量取 5 次的中位数。单独进程的路径波动大（同一条路径两轮之间最多差 49%），同一进程的路径两轮之间差不到 10%。读数是每个值的耗时（两轮）：

| 调用方式 | 一次 1 个值 | 一次 1000 个值 | 服务进程的常驻内存 |
| --- | --- | --- | --- |
| Go，同一进程（现在的做法） | 0.22 µs | 0.15–0.17 µs | — |
| Rust，cgo 链进主程序 | 0.25–0.26 µs | 0.14–0.15 µs | — |
| Rust，编成 WASM 由 wazero 在同一进程里跑 | 0.28 µs | 0.16–0.17 µs | — |
| Go，单独进程，HTTP，Unix socket | 61–92 µs | 2.0–2.1 µs | 24 MiB |
| Rust，单独进程，HTTP，Unix socket | 63 µs | 1.6–1.7 µs | 5 MiB |
| Go，单独进程，gRPC，Unix socket | 89 µs | 1.8 µs | 30 MiB |
| Rust，单独进程，gRPC，Unix socket | 66–68 µs | 1.3–1.4 µs | 4 MiB |
| Go / Rust，HTTP，本机 TCP | 100–102 / 78–82 µs | 1.9–2.1 / 1.6–1.8 µs | 24 / 5 MiB |
| Go / Rust，gRPC，本机 TCP | 118–119 / 89–90 µs | 1.5–1.7 / 1.0–1.3 µs | 29 / 4 MiB |
| Go，现在的 Gear 程序（带 gearkit 的中间层），HTTP，Unix socket | 81–113 µs | 2.0–2.2 µs | 17 MiB |

另有一条“Go 照 Rust 的算法逐行移植”的路径，用来分开语言与写法：原来的 Go 写法（`time.Parse` 解析日期、`map` 查省份）比它慢约一倍，换成同样的算法后，现在的 Go 与它在波动之内。

结论：
- **语言本身看不出差别**：同一个算法，Go 与 Rust 在波动之内；一次只查一个值时 Go 反而快一点，Rust 要跨一次 cgo 或 WASM 的边界。
- **在同一个进程里调，比走一趟进程间调用快约三百倍**：一次只查一个值时，单独进程每次要 60–120 µs，同一进程约 0.2 µs；一次 1000 个值时差约十倍。所以这个 Gear 用 Go、编进主程序。
- **Rust 也能在同一进程里调**：cgo 每次调用多约 0.04 µs；WASM 不用 cgo、能交叉编译、Rust 那边出错只在沙箱里，每个值再多约 0.02 µs 的拷贝。
- **要单独部署时，Rust 的服务更省**：服务进程的 CPU 约是 Go 的三分之一到二分之一，常驻内存约五分之一（4–5 MiB 对 24–30 MiB）；大批量时 gRPC 比 HTTP 加 JSON 快；本机 TCP 比 Unix socket 慢。

候选库出了新版本或有了新的库时复测。

## 版本

发布打 `vX.Y.Z` 标签。契约按语义化版本：契约有破坏性改动就升主版本。

## 许可证

Apache-2.0。
