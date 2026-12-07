# identifier

校验并解析各类编号与代码。每个操作收一批值（最多 1000 个），按顺序给出每个值的结果：`valid`、发现的问题 `problems`、规范形式 `normalized`，以及值里编码的各部分。值不合法是正常的结果，不是错误；错误只用于整个请求无法处理的情况。`problems` 的取值随号码的种类增多，调用方遇到不认识的值，按“因别的原因不合法”处理。

- 契约：[`contract/openapi.yaml`](contract/openapi.yaml)；清单：[`gear.yaml`](gear.yaml)。
- 各语言的实现都要通过的用例：[`tests/cases/`](tests/cases/)。
- Go：`github.com/ZhijieGears/identifier/v3`；`identifier.New(dataDir, config)` 读数据包目录、实现生成的 `gen.Handler`，并给出加载单位（`identifier.Open(dataDir, config)` 给出 `http.Handler`），launchpad 在进程内直接调，远程调用用 `gen.Client`，签名相同。
- 加载单位（gearkit 的 `Units`）只有一个 `phonemeta`：数据包（mmap 打开，按它自带的地区与国家代码索引就地查找，加载时不建索引；一个地区的号段在第一次用到时解码并留下）与号码的通用正则；默认在启动时加载，配置的 `lazy` 写上它就第一次查电话号码时才加载。其余的检查不建任何东西：表是 `switch` 与常量，包初始化时什么都不分配。
- 单独运行：`gear-identifier serve --data DIR [--fetch]` 加 `--socket PATH` 或 `--port N`；`/healthz`、`/manifest` 与 `Gear-Timeout` 头来自 [gearkit](https://github.com/ZhijieGears/gearkit)。

按国家的号码（个人身份号码、企业与税务登记号、车牌号、证件号码）在请求里带 `country`（ISO 3166-1 两位代码），现在支持中国（CN）与西班牙（ES），别的国家等项目要用时再加。

不用模型、基础服务或别的 Gear；数据包只有电话号码的号段 `phonemeta`，其余的号码不用数据包。中国身份证的地区只查到省级（前两位）；六位的区划码每年都变，项目需要时做成数据包。

外国人永久居留身份证按国家移民管理局 2023 年的通知：12 月起的 18 位号码（9、受理省份、数字的国籍代码、出生日期、顺序码与身份证同样的校验码）全部查，受理省份只认内地的省级代码（台湾的 71 与居住证的 81 至 83 不受理永居证）；此前的 15 位号码不查最后的校验位，算法没有公布。

证件号码（`checkTravelDocument`）只查格式，不查是否签发：中国照国家移民管理局的《出入境证件简明手册》，含普通护照、往来港澳与往来台湾通行证、港澳居民来往内地通行证（含非中国籍的 HA、MA）与台湾居民来往大陆通行证，号码后面带的换证或签发次数单独给出；公务与外交护照的号码规则没有公开，不在内。西班牙只有 2009 年 6 月起的护照（PRADO）；身份证与外国人号码是 DNI 与 NIE，在个人身份号码里。

车牌号只查格式，不查号码是否发过：
- 中国照 GA 36-2018 与 2026 年的第 2 号修改单（小型新能源号牌加了 P 至 T 与 L 至 N 开头的序号）；发牌机关只查是一个字母，不对照附录 A 的表，各省启用了哪些字母常有变动。使馆、领馆号牌不在内。
- 西班牙照《车辆总条例》附件十八：现行的全国格式、带类型字母的各类号牌，以及 2000 年以前发的、现在仍在路上的省份号牌；外交与国家机关号牌不在内。

IBAN（`checkIban`）按 SWIFT IBAN Registry 的 89 个国家的 BBAN 格式查长度与字符，再查 ISO 7064 MOD 97-10 与 ISO 13616-1 的校验位范围（02 至 98）；注册表把奥兰、根西岛与法国的海外领地等列在 FI、GB、FR 名下，它们没有自己的 IBAN 国家代码。格式取自 schwifty 2026.11.4 从注册表 TXT 版整理的数据（swift.com 不让程序下载），注册表更新时照它改 `ops/iban.go` 的表、发 Gear 的末位版本。

国家代码（BIC、ISIN 与运单号的两位代码，机读区的三位代码，永居证的国籍代码）只认 ISO 3166-1 现行分配的 249 个，只带代码、不带名称，是 `ops/country.go` 里的常量：两位代码取 IANA Language Subtag Registry（File-Date 2026-11-30）里没有废止的两位地区子标签，去掉自用代码与 ISO 3166/MA 特别保留的代码；三位与数字代码取 Unicode CLDR release 49 对这 249 个的对应。已撤销的代码（例如西德的 280）不认。ISO 3166 改动时照这两个来源改，作为 Gear 的补丁版本发布。

标准号（`checkStandard`）解析并规范化 ISO、IEC、CEN 与 CENELEC、中国（国家、行业、地方、团体标准，含修改单与采用国际标准的写法）与西班牙 UNE 的标准号，给出机构前缀、文件类型、号、部分、年份、修改件与它采用的标准。Gear 不带标准清单：标准是否现行每天在变，由 launchpad 在请求的 `statuses` 里传入它知道的状态，Gear 按规范化后的标准号对上；不带年份的引用取现行的那一版。传入的状态没覆盖的值只按写法判断。行业标准代号只查是两个字母，不对照国家标准委公布的代号表；草案与别国机构的写法不在内。

电话号码（`checkPhone`）照 Google libphonenumber v9.0.45 的 `PhoneNumberUtil` 解析、校验与格式化，全世界的号码都按同一套规则：国际写法（`+41 44 668 18 00`）、带请求里 `country` 的国际冠字（中国的 `00`、美国的 `011`）、本国写法（按 `country` 读）、tel URI（RFC 3966，含 `phone-context`）、字母号码（`1-800-FLOWERS`）与分机（`ext. 123`、`x123`、`;ext=123`）都能读；给出 E.164、国际、本国与 RFC 3966 四种写法、号码类型与所属的国家或地区（+1 的号码分到加拿大等，+44 的分到泽西等；+800 这类不属于国家的号码不给国家）。号码落在号段规划之外、长度却可能的，报 `numbering_plan`；调用方要放宽（号段刚开放、数据包还没跟上）时可以按它判断。号段是数据包 `phonemeta`：`data/` 的配方从 libphonenumber 发布的 `PhoneNumberMetadata.xml`（Apache-2.0，原文与许可证在 `data/phonemeta/sources/`，随包带上）取出各地的号段、长度与格式，照它的 `BuildMetadataFromXml` 处理；libphonenumber 约两周发一版号段，数据包的更新周期因此是 `P2W`（清单的 `updates`）：`checkPhone` 的回答在 `version`（所用的包的版本，即取回来源的日期）旁边带 `stale`，版本的日期过了两周就是 `true`，表示号段可能落后于 libphonenumber（新开的号段会报 `numbering_plan`），答案照样是这个包的；`/healthz` 同样列出可能过期的包（launchpad `docs/platform/gears.md` 3.3 节）。更新号段：改配方里的 libphonenumber 版本、重取来源、发新的数据包，清单指向它、测试在新数据上跑过（`tests/sources/python-phonenumbers/` 用同一版本的 phonenumbers 重写），再发 Gear 的末位版本。没有装数据包时 `checkPhone` 报 `data_missing`（503），其余操作照常。未决：运营商（功能目录里有；libphonenumber 另有按号段的运营商表，只覆盖手机号码，携号转网后不准）要不要做、怎样做，待维护者定；地理位置也还没有做。

每个功能做到了哪一步、依据哪些标准与法规、比过哪些候选、选了哪个：[`candidates.yaml`](candidates.yaml)。

## 候选与选择

服务的需求：launchpad 在同一进程里调，用在表单校验与成批导入上，一次请求最多 1000 个值，要求与界面的一次往返相比可以忽略。

怎样量与上一次的结果见下面；每个值不到 0.3 µs（机读区与标准号不到 1 µs）。电话号码按各国号段的正则解析与格式化，每个值约 11 µs、分配约 560 B，号段数据常驻约 0.18 MB（只解码用到的国家），按读数与候选比（结论见下面）。

每个部分比过哪些候选、各自的适配、读数、选了哪个与为什么都在 [`candidates.yaml`](candidates.yaml)（Gear 页面按它画出对比），这里只写结论。每个候选先跑共用的用例，再比耗时、CPU、分配与常驻内存；都从写出来的原始值开始计时：库的那一份包括 Gear 调它之前要做的规范化，自己的代码还要构造完整的结果。

- **都用自己的代码，并且已经足够强**：用例全过；除电话号码（见下）以外每个值 0.06–0.8 µs、分配不到 200 B，一次 1000 个值也远小于外面那次调用，换实现对项目没有实际差别，复查时不再找新的候选（launchpad `docs/platform/gears.md` 2.3 节）。现成的库各有判错或缺功能（不查出生日期与地区、不查组织机构代码、接受空值、把签证当成 TD2 与 TD3、不认 IMEISV 等），用例全过的几个（`guanguans/id-validator`、`criptalia/spanish_dni_validator`、`skowalak/isbn`、`trisacrypto/lei`）慢、没有发布版本或多一个依赖；每一项的理由在 `candidates.yaml` 的 `rewrite` 与 `why`。所以按计时的门槛（launchpad `docs/platform/gears.md` 2.3 节：至少两个候选通过适配）只有中国居民身份证、西班牙 DNI 与 NIE、ISBN、LEI 四个部分计时，`bench/compare` 里只列它们通过适配的候选；其余部分只有自己的实现通过适配，不计时，对比程序照样跑出各候选的用例通过数。四个计时的部分（2026-12-06，`bench/results/2026-12-06-41b3bb8/`，量时隔壁在编译、别的程序占着 2–3 核，两轮之间的差算波动）都留自己的：中国居民身份证 76–86 ns 对 `guanguans/id-validator` 92–126 µs，西班牙 DNI 与 NIE 117–134 ns 对 422–462 ns，ISBN 180–197 ns 对 375–410 ns，LEI 196–208 ns 对 `trisacrypto/lei` 217–231 ns（相差在波动之内，性能相当时留现在的 main）。加载：`phonemeta` 单独加载约 0.5 ms、堆约 94 KB（主要是号码的通用正则），全部单位在启动时加载约 0.84 ms、89 KB。ISIN 的两个库不查国家代码，收下校验位对、前缀没有分配的 `ZZ0378331001`，这个用例守着这一点。
- 个人身份号码先按号码分派（加外国人永久居留身份证时），中国居民身份证每个值多约 18 ns（同一时间新旧两版交替各跑 5 次：约 95–102 对 113–120 ns，`bench/results/2026-12-04-travel/pair-cn-resident.txt`）；只去空白一次的写法量不出差别，没有采用。
- 西班牙 NIF 的 K、L、M 号码：法规（Orden EHA/451/2008、RD 1065/2007）只规定号码的组成，不给算法，也不规定法人号码用数字还是字母；所以照参照 python-stdnum 按 DNI 的模 23 算，法人号码的两种写法都收，用例不覆盖有争议的写法。
- 机读区：ICAO 9303 允许的长证件号与部分未知的出生日期照原文处理，参照的 Python 库 mrz 0.6.2 不支持这两种，用例说明里写明。
- 标准号：Go 没有解析标准号的库，pubid 的各版要另起进程、都没有 UNE；没有差分参照（pubid 要 Ruby 或 Node 运行时，它的测试集没有许可证，不能存成向量），正确性由用例守住。
- IBAN：换成自己的代码，各国的格式取自 SWIFT IBAN Registry（经 schwifty 整理的 89 个国家）；原来的 `jbub/banking` 初始化时建表、只认 75 个国家。在 `jbub/banking` 认得、结构相同的国家上与它逐个比（注册表的示例与它们每个只改一个字符的值；`bench/vectors` 把它的判断写成 `tests/sources/jbub-banking/`，测试逐条比）。14 个用例全过，每个值 0.28–0.29 µs，与最快的 `jbub/banking`（0.27–0.28 µs，错 2 个）相当，已经足够强（`bench/results/2026-12-05-97ea401/`）。
- 电话号码：自己照 libphonenumber v9.0.45 移植，号段读数据包，72 个用例全对；Go 的两个移植错 6 个与 25 个、更慢，号段编进库里。参照是 phonenumbers 9.0.45（libphonenumber 的 Python 移植，同一份号段）：它对用例与每个地区每个示例号码的多种写法（约一万三千个值）的结果存在 `tests/sources/python-phonenumbers/`，测试逐条比全部字段。Rust 的两个按原生方式测过（`bench/rustphone`）：`rlibphonenumber`（号段也是 9.0.45）用例全过、每个值 3.07 µs，比自己的 10.8–11.1 µs 只快约 8 µs，对项目没有实际差别，却要常驻约 66 MB（自己的约 0.18 MB）并且号段编进库里，所以不为它定交付形态；`phonenumber` 错 7 个、每个值约 1.3 ms。自己的已经足够强（`bench/results/2026-12-05-97ea401/`）。libphonenumber 出新版、数据包换版本时只要测试通过，不重测；nyaruka 出了跟上号段的新版时复测。

测量：Intel i5-12450H，Linux 7.0，性能电源模式；用 devkit 的 `gearbench` 量（每轮把每个候选跑 5 次取中位数，连跑两轮；用法与 `bench/` 的约定见 devkit 的 README），Go 与工具的版本记在每次测量的原始输出里（`bench/results/` 下各自的目录）。只在比性能时测，比哪几个部分就测哪几个；不比性能的改动（Go、依赖、对比程序、重构）只要测试通过，读数不重测。波动：两轮的中位数之间最多差 20%，相差不到约四分之一的不算证据；不同时间的两次测量之间整体可差约 1.5 倍，所以比较两个版本时在同一时间成对交替地跑。常驻内存由 `bench/footprint/` 里计时部分的每个候选单独的程序量（devkit 的 `bench.Footprint`）：只带这个候选、反复跑这一部分的用例、释放用例之后比 `baseline` 多占的堆。不计时的部分留着旧量法的读数：自己的代码作为一个包跑全部用例、回收之后比只引入契约类型的基线多占的堆，各部分的常驻内存都是整个包的，同一程序两轮相差最多约 6 KiB；其中 2026-12-05 以前的还含当时 `mavolin/standards` 在初始化时建的国家代码表约 64 KiB，换成常量以后没有这一份，不比性能所以没有重测。这些检查只用 CPU，没有 GPU 的读数。对比程序在 [`bench/compare/`](bench/compare/)（单独的模块，候选库不进这个 Gear 的依赖；每个候选的适配在 `bench/adapt/<候选>`，`Prepare` 在计时之外取出用例的值，`Run` 是计时的调用），Rust 的候选在 `bench/rustphone/`（跑它要 Rust 工具链）。

参照的输出存在 `tests/sources/`，每个文件的头部 `reference` 写明 `name`（与 `candidates.yaml` 里的候选名一字不差）、`version`、`runtime` 与调用方式 `settings`，Gear 的测试逐条比：`python-stdnum/` 是 python-stdnum 2.2 对 ISBN、IMEI、LEI、ISIN 与西班牙 DNI、NIE、NIF 用例的判断（`bench/stdnum/vectors.py` 用 `uv` 写），`jbub-banking/` 见上面的 IBAN，`tracking_number_data/` 是 S10 运单号的测试号码（数据表，`lang: data`），`mrz/` 是 mrz 0.6.2 对机读区用例的判断（`bench/mrz/vectors.py` 用 `uv` 写；它不支持的长证件号与部分未知的出生日期两条在 `sources_test.go` 的 `mrzDiffers` 写明理由），`python-phonenumbers/` 是 phonenumbers 9.0.45 对电话号码的结果（`bench/phonenumbers/vectors.py` 用 `uv` 写；数据包换 libphonenumber 版本时用同一版本的 phonenumbers 重写）。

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
