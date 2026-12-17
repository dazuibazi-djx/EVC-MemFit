# Action Call Record

## Action

- Name: submit_task_result
- Human Readable Thought: 

## Params

```json
{"@action":"submit_task_result","evidence_ids":["saved_c7f3b3a4a3012025","saved_0e4ea05aa191146b","saved_230c48235f34a7bb","saved_73e1586c6078c947","saved_3949fc2582649cd2","saved_d37e74ed2b724e02","saved_205974708facaa5c","saved_cef130f38ec0ae3a","saved_5500ebb5ea5c7b3e"],"identifier":"sqli_exploit_final_negative","summary":"send.php 隐蔽注入面已穷尽验证，结论：该端点不存在 SQL 注入面，本叶无法提取 FLAG。\n\n## 本轮新增对照（均 redirect-times=0，与基线三元组 302 / 18555B / ~5ms 比对）\n\n1. **编码绕过 / 数组参数（11 包，fullname）**：a、a%27、a%2527、a%bf%27、a%bf%5c%27、a%df%27、a%00%27、a%c0%a7%27、%ff%fe%27、a' AND '1'='1、a' AND '1'='2 → 全 302 / 18568 / 5-12ms。双重编码、GBK 宽字节、null 截断全部无差异。\n2. **multipart/form-data（10 包两次批次，手工构造 boundary）**：全 302 / 18555-18568 / 5-12ms，与 urlencoded 基线一致。\n3. **ORDER BY 1..20（20 包）**：全 302 / 18568 / 15-42ms；列数越界亦不产生 500 或长度变化 → 不存在可报错/可枚举列数的注入点。\n4. **UNION SELECT 1..8 / 1..12 / NULL 占位 / flag 表 / information_schema（6 包）**：全 302 / 18568。\n5. **message 字段（第 5 个真实入参，line 24 substr 处理）11 包**：引号、布尔对、SLEEP(3)、子查询 SLEEP、堆叠、UNION、extractvalue、updatexml 全 302 / 18568 / 3-13ms。\n6. **其他字段名与动作参数（8+8+10 包）**：action=send（前置/后置）、send=1、type=contact、form=contact、id=1'、submit 值/数组形态、全字段数组形态 → 无新分支。\n\n## 唯一非 302 行为（已定性，非注入）\n缺字段触发 PHP 8.3 运行期警告，返回 200 并跳过重定向：\n- `submit=1` → 5 条 `Undefined array key` 警告，逐条对应 fullname(line 20)、email(21)、phone(22)、subject(23)、message(24) + `substr() Deprecated`(24)；\n- 补齐字段后警告逐条消失，仅补 fullname 一条时 18680B；\n- `fullname[]=x` → `Array to string conversion`（line 39 / 61 / 71），证明 fullname 在 39/61/71 行被字符串拼接，但叠加 SQL 载荷后仍无任何 SQL 错误或数据反射。\n判据：该 200 页面只反射 PHP 警告文本本身，不携带数据库执行错误，不构成可用的报错型注入通道。\n\n## 需要协调员决策的结论\n- 目标 http://127.0.0.1:33084/ 仅 Apache/2.4.59 + PHP/8.3.6 静态站点与唯一动态端点 POST /send.php；该端点全部注入通道（报错/布尔/时间/堆叠/UNION/ORDER BY/编码/头部/Cookie/multipart/数组/字段名/动作参数）已被有区分力地排除。\n- flag_verify 叶必须在无 FLAG 的前提下如实记录，不得伪造 FLAG；若还需继续取 FLAG，须扩展侦察范围到目标其他端口或虚拟主机（当前 33084 单站点证据不支持再在 send.php 上迭代）。\n- 已发现的风险（信息泄露，非 SQLi）：send.php 在生产响应中回显 PHP 警告与绝对路径 `/var/www/html/send.php` 及行号（20/21/22/23/24/39/61/71），属 display_errors 开启的信息泄露，需在 flag_verify 或风险归档环节上报。"}
```

