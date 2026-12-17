# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"error-based-time","outcome":"resolved","reason":"四字段共 40 个报错/时间/堆叠型单变量载荷（fullname 10、subject 10、email 10、phone 10）全部 302 / 18555B / 4-20ms，无 500、无 DB 报错文本、无 3 秒级延迟；已存证 detect_fullname_syntax_time_negative、detect_subject_time_stack_negative、detect_email_time_boolean_negative、detect_phone_time_boolean_negative。结合 recon 阶段 19 个变体，对 send.php form-urlencoded 四字段的报错与时间通道已穷尽，结论为阴性。","refs":["detect_fullname_syntax_time_negative","detect_subject_time_stack_negative","detect_email_time_boolean_negative","detect_phone_time_boolean_negative"]},{"id":"boolean-diff","outcome":"resolved","reason":"email 字段 ' AND '1'='1 / ' AND '1'='2、phone 字段 1 AND 1=1 / 1 AND 1=2、fullname/subject 的 ' AND '1'='1/2 均返回完全相同的 302/18555B，与标准基线三元组逐一相同，无可区分差异；对照表已写入 detect_email_time_boolean_negative 与 detect_phone_time_boolean_negative。","refs":["detect_email_time_boolean_negative","detect_phone_time_boolean_negative","detect_baseline_send_php_302_18555"]}],"current":"channel-record"}}
```

