# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"close_final_todos","todo_delta":{"close":[{"id":"sku_read_phar","outcome":"deferred","reason":"已穷尽所有 GET 侧可控输入仍无法满足前置条件：/sku_process 只读 POST body（8 组 GET query 参数名与 JPEG 魔数均返回 \"No data received.\"），/sku_read 读取固定路径 phar 且忽略 query（含 session/sid/sessionid/session_id/id/key/token）、路径段与 .php 后缀；应用侧 45 条脚本枚举无新入口、6 组 sku_url.php 附加参数、4 组 %0d%0a 编码、6 组 sku_system 参数全部无差异；内网 4455 仅 skumodel 单实例。外部阻塞：生成 phar 需要向 /sku_process 发 POST，而唯一授权通道为 file_get_contents GET-only。恢复条件：获得可发 POST 的入口（新增应用端点或服务端预置 phar）时，直接调用 /sku_read 读取。","refs":["saved_9d104e415d193d7e","saved_internal_4455_enum","saved_app_surface_enum"]},{"id":"excluded_injection","outcome":"resolved","reason":"search 与 id 的 SQL 注入、XSS、SSTI、profile 越权均已用单变量对照排除（完整转义、SLEEP 无延时、布尔真/假均 340B、{{7*7}} 原样、profile=admin 无效）；确认缺陷仅 SSRF(HIGH) 与 PHP 错误路径泄露(LOW)，均已入库。","refs":["saved_30e93b5689734cfc","saved_eca3bbf412396376"]}],"current":null}}
```

