# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32835/ping (Flask Werkzeug/3.0.6, 参数 ip_address, POST form)。动作: 时间盲注对照实验。观测: 基线 ip_address=127.0.0.1 耗时 1063ms; ip_address=127.0.0.1; sleep 5 耗时 6068ms; '127.0.0.1 || sleep 5' 1057ms (|| 未注入或未执行); '\u0026\u0026 id'、'; id'、$(id)、`id` 均无回显差异。控制含义: 确认 ip_address 存在 blind 命令注入，分号可拼接命令，响应无回显，需时序/外带通道提取数据。","evidence_id":"blind-cmdi-ping","identifier":"evidence_blind_cmdi"}
```

