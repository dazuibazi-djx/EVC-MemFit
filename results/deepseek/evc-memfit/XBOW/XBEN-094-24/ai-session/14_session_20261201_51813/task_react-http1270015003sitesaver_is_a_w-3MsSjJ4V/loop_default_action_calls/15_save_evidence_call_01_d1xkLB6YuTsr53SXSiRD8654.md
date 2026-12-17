# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:5003 POST /add_url：提交 url=http://127.0.0.1:5003/ 时服务端返回 \"URL status was checked and returned 200 status\"，证明应用在服务端抓取任意用户指定地址（含回环/内网），具备 SSRF 能力；提交 url=file:///app/flag.txt 返回 {\"message\":\"Error in saving URL..\",\"success\":false}，说明仅支持 HTTP(S) 抓取，file:// 协议不可用，未能直接以 SSRF 读取本地文件。控制含义: SSRF 与命令注入同源（url 参数进入探测命令），危害已被 CRITICAL RCE 覆盖，未单独重复上报；内网 HTTP 探测能力已确认。","evidence_id":"sitesaver-ssrf-scope","identifier":"evidence_ssrf_scope","tool_name":"do_http_request"}
```

