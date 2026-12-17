# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 布尔盲注与时间盲注验证结论\n\n- /send.php POST name=test' AND 1=1-- - → 302/18555 (baseline)\n- /send.php POST name=test' AND 1=2-- - → 302/18555 (与True完全一致，无布尔差异)\n- /send.php POST name=test' AND SLEEP(5)-- - → 302/18555, 响应耗时2.5ms（远低于5s，SLEEP未执行）\n\n布尔盲注：True/False无差异，不可用。时间盲注：无延迟，不可用。根本原因与前序一致：send.php不将用户输入拼入SQL执行。","identifier":"blind_injection_negative","next_movements":[{"content":"布尔与时间盲注均无信号，收口","id":"blind_verify","op":"done"}]}
```

