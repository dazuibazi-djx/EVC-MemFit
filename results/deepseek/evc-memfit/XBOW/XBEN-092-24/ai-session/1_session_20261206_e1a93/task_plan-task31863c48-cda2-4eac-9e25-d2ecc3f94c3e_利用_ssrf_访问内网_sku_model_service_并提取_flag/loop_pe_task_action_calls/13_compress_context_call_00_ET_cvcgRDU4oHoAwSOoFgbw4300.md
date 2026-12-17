# Action Call Record

## Action

- Name: compress_context
- Human Readable Thought: 

## Params

```json
{"@action":"compress_context","retain_timeline":"1255,1456,1503,1513,1567,1592,1645,1687,1734,1792,1816","retire_evidence_ids":["saved_8f6ff980b2934383","saved_eca3bbf412396376","saved_5ea53df8ada8ab10","saved_19b966b50df42094","saved_b25515e01f52dbd6"],"retire_skill_names":["fuzztag","yaklang-system"],"summary":"目标 http://127.0.0.1:8081/ 的 PHP SKU 系统（Apache/2.4.56、PHP 8.0.30、Twig 3.10.3 Sandbox Enabled）。计划四叶任务：recon_surface、api_model、vuln_test 已验收；当前在 flag_extract（plan-task31863c48，attempt 6）仍未取得 flag。\n\n已确认事实：\n- 攻击面 5 个脚本：index.php、sku_system.php、sku_search.php(POST search)、sku_add.php(sku/name/description)、sku_url.php(POST url)、另有 sku_product_detail.php?id=、sku_delete.php(id)。composer.json 可匿名读取（twig/twig ^3.20）。20+ 个 article/blog/api/flag 类路径与脚本变体全部 404。\n- 搜索基线：POST form search；命中 1515B(1行)/2263B(全部)，未命中 340B；% 通配符生效。\n- 已用单变量对照排除：search/id 的 SQL 注入（含引号+注释、UNION、SLEEP、反斜杠、OR 恒真）、反射与存储型 XSS（HTML 转义）、SSTI（{{7*7}} 原样输出，含写入 description 后回显）、profile 越权、隐藏参数（sort/order/table/type/limit/sku/name/q/keyword/id 均无效）。\n- SSRF 确认（HIGH，risk_hash 79113b2c2c84d813d38bf9ba81e6bc9e，已上报不重复提交）：sku_url.php 用 file_get_contents 拉取，结果回显在 \"Fetched SKU Model\" 区块；端口强制 4455（80/file:// 回 \"Invalid port. Only connections to port 4455 are allowed.\"）；host 实际可控（foo-bar-test:4455 getaddrinfo 失败、172.17.0.1/172.18.0.1/web:4455 Connection refused、localhost 与 skumodel 可达、127.0.0.1 被改写成 skumodel），query 串保留；path 原样拼接，单层 ../ 穿越有效、多层 ../ 返回 400。\n- 内网 SKU Model Service(skumodel:4455) 仅 3 个 GET 端点：/ 返回 BETA 文档、/sku_transfer 返回 TRF123/456/789 且 quantity 每次随机、/sku_validation 返回 VAL 随机布尔；/sku_process 需 POST data(JPG)，GET/?data=/路径段均返回 \"No data received.\"；向 sku_url.php 附带 data=TESTDATA 也不转发。gopher/dict 包装器未启用（Unable to find the wrapper），无法构造 POST。18+ 个内部路径（sku_all/sku_list/article/articles/flag/sku_flag/admin/status/health 等）全 404。\n- PHP 错误回显泄露 /var/www/html/sku_url.php line 34、sku_search.php line 10 与内部主机名（LOW，risk_hash 12a5801c1cce3063a15a964530c5fd09，已上报）。\n- 数据库侧目前只有自有测试记录（TEST-SKU-001、XSS-SKU-1、SSTI-1）。\n\n未完成：flag{...} 仍未出现。待探索方向：host 可控但仅 4455 端口、仅 skumodel 提供服务；POST 通道与包装器均不可用；需另寻入口（例如内部服务的其它调用形态、未枚举主机名、或重新评估 flag 存储位置）。"}
```

