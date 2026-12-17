# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"sku_read_phar","outcome":"deferred","reason":"已穷尽 /sku_read 的可控输入：20+ 查询参数名（file/path/name/data/sku/phar/pharfile/phar_path/pharpath/filepath/file_path/filename/load/read/src/archive/datafile/p/f/target）、6 组路径段（/etc/passwd、/sku、/model、/sku_model、/upload、/flag、/tmp/sku）、5 组穿越（/../index.php 归一化为 /index.php 返回文档 1159B；/../../etc/passwd 被后端 400 拒绝）、以及最新会话 id 作为路径段（/sku_read/e2ff2348c44dc104d9029eea12b891f0 与 .phar 变体）均返回同一 \"Phar file not found.\" → 读取固定路径 phar，该文件只能由 /sku_process（文档明示 Method: POST, data=JPG）创建；而 SSRF 通道为 file_get_contents，无法发 POST（method/http_method/type/content/data 参数均不生效，raw body + query url 时 url 为空）。恢复条件：获得可发 POST 的通道或服务端预置 phar。","refs":["saved_93a230a4770fd2e1"]},{"id":"evidence_flag","outcome":"deferred","reason":"未取得 flag{：MySQL 侧不可注入且库内仅 4 条自有记录（id=5..12 均 198B not found）；4455 侧 /sku_transfer、/sku_validation 为随机诱饵数据，/sku_process 与 /sku_read 依赖 POST 与 phar 文件，GET-only SSRF 无法触发；直连 127.0.0.1:4455 为 Python BaseHTTP 诱饵（所有路径 302 到 /sku_process?data=VAL456 循环），非真实服务。无任何响应包含 flag{，不能凭空构造 flag_capture。","refs":["saved_93a230a4770fd2e1"]}],"current":null}}
```

