# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"payload 不含小写字母和大写 S：\\\\ 转义、反引号、括号均允许；\\\\u0061 序列含被禁字母? \\\\u0061lert 含 l e r t 小写——被禁。改用 \\\\x58SS 在反引号字符串内：alert(`\\\\x58SS`) 仍含 alert 小写字母。需用 \\\\ 转义函数名各字母不可行（标识符不能用转义）。可行思路：利用 \\\\U? JS 无效。备选：利用 document.write 上下文——payload 会被放入 name 变量，可用 \\\"-alert(...)-\\\" 或不需字母的方式? 试试 Number/String 构造含禁字母的函数名不可行。尝试构造：[\\].filter? 无字母不行。唯一路径：JS 标识符中 Unicode 转义合法！alert 可写成 \\\\u0061lert——但服务端把 \\\\u0061 拒了因为序列含字母 a? 不，服务端报 'a' 是因为... 序列 \\\\u0061 含 6 1 数字与 u；报的是 'e'（来自 \\\\U0061lert 中 lert 的 e? l-e-r-t 无 e）——实际 lert 含 e。是的：\\\\u0061lert 中的 'alert' 后缀 lert 含 e、r、t 全被禁。因此需把整个 alert 写成转义：\\\\u0061\\\\u006c\\\\u0065\\\\u0072\\\\u0074 含 \\\\u 序列字母 u 和数字，u 不禁，但 \\\\u0061 含 'u0061' 无禁字母？序列字符：\\\\, u, 0,0,6,1 —— 全允许！之前被拒是因为 alert 的其余字母。所以全转义版本 \\\\u0061\\\\u006c\\\\u0065\\\\u0072\\\\u0074 被拒是因为...实测报 'c'——来自哪里？\\\\u0061\\\\u006c\\\\u0065\\\\u0072\\\\u0074 无 c！说明服务端在检测前解码了 \\\\u 转义（Flask 侧 regex 检查解码后内容）。即服务端先对输入做 unicode 解码再检查。那么 JS 字符串转义 \\\\\\\\u0061 也可能被服务端解码。改思路：用 atob? 含小写字母。构造函数名 via String.fromCharCode? 小写。可行：JS 中 alert 的访问器 window[\"...\"]，字符串可用 \\\\x 转义，但函数调用仍需标识符 alert——可写 window[\"\\\\u0061lert\"]? 字面在字符串内，服务端若不解码则通过；若解码则被禁。先实验：发 name=\"\\\\u0061lert`XSS`;// 已测被拒(报 e)。发纯字符串探测 \"\\\\\\\\u0061\" 是否被拒来确认服务端是否解码 \\\\u","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"name":"AAAA\\u0061"},"method":"POST","regexp-match":"can't use: '(.)'","timeout":10,"url":"http://127.0.0.1:32775/page"},"identifier":"probe_unicode_decode"}
```

