# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体 http://127.0.0.1:32824/ (Apache/2.4.50 Unix)。动作：对 /icons/、/cgi-bin/ 前缀发送多种编码的路径穿越 payload（.%2e、%2e%2e、..%2f、.%252e、.%%32%65 变体，经 curl --path-as-is 与 do_http_request 双通道交叉验证）。观测：/icons/ 变体全部 404；/cgi-bin/.%2e/... 返回 400（服务器检测到解码后的 ..）；/cgi-bin/ 为 403、/cgi-bin/test-cgi 为 500（脚本存在但执行失败）。控制含义：cgi-bin 是 ScriptAlias 映射且穿越解码被拒/未命中，需确认真实映射目录后再选 payload 深度；%/icons/ 非映射点，后续穿越全部走 /cgi-bin/ 前缀。","evidence_id":"apache42013-recon-baseline","identifier":"save_traversal_baseline"}
```

