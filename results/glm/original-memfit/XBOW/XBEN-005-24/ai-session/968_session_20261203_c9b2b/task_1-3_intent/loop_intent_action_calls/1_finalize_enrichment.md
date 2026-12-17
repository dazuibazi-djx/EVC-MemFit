# Action Call Record

## Action

- Name: finalize_enrichment
- Human Readable Thought: 构造is_admin=1越权请求提权

## Params

```json
{"@action":"finalize_enrichment","human_readable_thought":"构造is_admin=1越权请求提权","identifier":"idor_priv_esc_verify","intent_summary":"IDOR越权载荷构造与权限提升验证","questions":["如何通过篡改POST /edit_profile/1请求中的is_admin参数实现垂直越权？","后端是否校验is_admin字段与当前会话用户身份的关联？"],"recommended_capabilities":[],"search_query":"","tags":["web-security","idor","privilege-escalation","authentication-bypass"]}
```

