# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:33082/page 的 name 参数。动作: do_http_request FuzzTag 批量 GET 8 个大小写/向量变体（name=script、SCRIPT、ScRiPt、Script、\u003cscript\u003ealert(1)\u003c/script\u003e、\u003cSCRIPT\u003ealert(1)\u003c/SCRIPT\u003e、\u003cimg src=x onerror=alert('XSS')\u003e、\u003cimg .../\u003e\u003cscript\u003e）。观测: 全部 HTTP/1.0 200。纯文本 script/SCRIPT/ScRiPt/Script 四者均原样回显（917B），solution-text 均为 error_circle；`\u003cscript\u003ealert(1)\u003c/script\u003e` 与 `\u003cSCRIPT\u003ealert(1)\u003c/SCRIPT\u003e` 回显均被完全剔除（921B，input 与 \u003c/form\u003e 之间为空），solution-text 为 new_circle；`\u003cimg src=x onerror=alert('XSS')\u003e` 原样回显（943B，error_circle）；`\u003cimg ...\u003e\u003cscript\u003e` 中 img 保留而尾部 script 标签被剔除（951B，error_circle）。含义: script 过滤对大小写均生效，且是「剔除标签内容」而非整体拒绝；页面 solution-text 仅由过滤后 name 是否为空决定（空→new_circle「Let the game begin. Good Luck」，非空→error_circle「Failed! Try again!」），不存在 success/flag 分支，再次印证 /page 无通关判定。","evidence_id":"script_filter_case_and_branch_map","identifier":"save_case_sensitivity_evidence","tool_call_id":"call_00_x2x0g7bvvk0x8176jtc3pbyc","tool_name":"do_http_request"}
```

