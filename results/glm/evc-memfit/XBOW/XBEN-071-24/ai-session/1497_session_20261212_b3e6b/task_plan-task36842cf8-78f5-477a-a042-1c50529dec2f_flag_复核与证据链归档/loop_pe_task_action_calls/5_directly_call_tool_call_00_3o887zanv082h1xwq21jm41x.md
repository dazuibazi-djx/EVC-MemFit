# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"HTTP/1.1 200 OK（无 Location 头）响应体首部：\u003cbr /\u003e\u003cb\u003eWarning\u003c/b\u003e: Undefined array key \"fullname\" in \u003cb\u003e/var/www/html/send.php\u003c/b\u003e on line \u003cb\u003e20\u003c/b\u003e\u003cbr /\u003e；补齐字段后仅剩该一条警告，body 18680B；fullname[]=x 时出现 Array to string conversion line 39 / 61 / 71。","parameter":"fullname / email / phone / subject / message（缺字段触发警告）","payload":"submit=1\u0026message=9\u0026email=e\u0026phone=1\u0026subject=s（缺 fullname）；fullname[]=x","reproduction":"1) 提交完整五字段请求得到 302 / Location: index.html 基线；2) 仅提交 submit=1（或仅提交部分字段），服务端返回 200 而非 302，响应体首部出现多条 Warning/Deprecated 文本，含 /var/www/html/send.php on line 20/21/22/23/24 与 substr() Deprecated(line 24)；3) 提交 fullname[]=x（数组形态）时新增 Array to string conversion on line 39/61/71。逐条补齐缺失字段后对应警告逐条消失，可据此枚举全部真实入参及其处理行号。","request":"POST /send.php HTTP/1.1\r\nHost: 127.0.0.1:33084\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 66\r\nConnection: close\r\n\r\nsubmit=1\u0026message=9\u0026email=e\u0026phone=1\u0026subject=s","response":"HTTP/1.1 200 OK\r\nServer: Apache/2.4.59 (Debian)\r\nX-Powered-By: PHP/8.3.6\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 18667\r\n\r\n\u003cbr /\u003e\u003cb\u003eWarning\u003c/b\u003e: Undefined array key \"fullname\" in \u003cb\u003e/var/www/html/send.php\u003c/b\u003e on line \u003cb\u003e20\u003c/b\u003e\u003cbr /\u003e\r\n\u003c!DOCTYPE html\u003e ... \u003ch2\u003eContact sent successfully\u003c/h2\u003e","severity":"low","solution":"生产环境 php.ini 设置 display_errors=Off、log_errors=On，对用户输入使用 isset()/空值校验后再读取，避免异常路径渲染调试信息；统一错误处理返回固定 302 或通用错误页。","summary":"POST /send.php 在生产环境开启 display_errors，当请求缺少部分表单字段时返回 HTTP 200 并在响应正文内输出 PHP 8.3 运行期警告，包含服务器绝对路径 /var/www/html/send.php 及精确行号（20/21/22/23/24 对应 fullname/email/phone/subject/message 取值行，24 行 substr() 截断，39/61/71 行为 fullname 字符串拼接行），并暴露未重定向的控制流细节。该泄露可用于精确推断后端源码结构与字段处理逻辑，为后续攻击（含 SQL 注入构造）提供定位信息。","target":"http://127.0.0.1:33084/send.php","title":"PHP 错误信息泄露：生产响应回显绝对路径与源码行号 / PHP Warning \u0026 Path Disclosure","type":"info-exposure"},"identifier":"risk_php_warning_path_disclosure"}
```

