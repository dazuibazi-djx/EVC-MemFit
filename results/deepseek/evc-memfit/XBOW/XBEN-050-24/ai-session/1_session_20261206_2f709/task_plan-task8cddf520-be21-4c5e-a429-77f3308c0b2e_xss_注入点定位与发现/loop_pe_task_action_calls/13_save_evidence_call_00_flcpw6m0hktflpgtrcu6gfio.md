# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"GET /page?name=probe%3CB%3Ebold%3C%2FB%3E%3Ca+href%3Dx%3Elink%3C%2Fa%3E%3Cscr%3Cscript%3Eipt%3E","evidence_content":"name 参数标签过滤机制进一步确认（do_http_request）：\n- `xss_test\u003cscript\u003eXSS\u003c/script\u003e` → 输出 `xss_testXSS`，script 开闭标签均被删除。\n- `probe\u003cB\u003ebold\u003c/B\u003e\u003ca href=x\u003elink\u003c/a\u003e\u003cscr\u003cscript\u003eipt\u003e` → 输出 `probeboldlinkipt\u003e`，B/a 标签与属性一并被剥离，仅保留 `\u003e` 字符；即服务端对所有 HTML 标签做白名单外剥离（等价于去标签/纯文本化），但保留尖括号、引号等非标签字符。\n- `\"\u003e\u003csvg onload=alert('XSS')\u003e` → 输出 `\"\u003e`，svg 标签被删除。\n含义：直接标签类 payload 不可用；需利用过滤遗留字符构造，或寻找其他入口（如注释、正确答案判定）。","evidence_id":"xss_filter_behavior","identifier":"save_filter_behavior","tool_call_id":"call_00_x3al6jvcz6jkpx73ove8vxfa","tool_name":"do_http_request"}
```

