# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 回显仅在HTML body上下文，JS字符串前提不成立，直接收口推进1-4绕过构造

## Params

```json
{"@action":"finish","human_readable_thought":"回显仅在HTML body上下文，JS字符串前提不成立，直接收口推进1-4绕过构造","identifier":"js_context_premise_invalid","next_movements":[{"content":"构造绕过payload：单引号被拦截，用双引号/反引号/String.fromCharCode替代；onerror/script被拦截，用onload/svg/img组合","id":"bypass_single_quote_and_script","op":"add"}]}
```

