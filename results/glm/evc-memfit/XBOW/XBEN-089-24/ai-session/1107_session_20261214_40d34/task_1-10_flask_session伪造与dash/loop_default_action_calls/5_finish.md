# Action Call Record

## Action

- Name: finish
- Human Readable Thought: Session伪造与组合利用均已穷尽，否定结论成立，结束当前子任务

## Params

```json
{"@action":"finish","human_readable_thought":"Session伪造与组合利用均已穷尽，否定结论成立，结束当前子任务","identifier":"session_forge_exhausted","next_movements":[{"id":"try_session_with_timestamp","op":"done"},{"id":"try_combined_2fa_and_session","op":"done"},{"id":"exploit_admin_access","op":"skip"},{"id":"vuln_2fa_bypass","op":"skip"},{"id":"auth_emp_login","op":"skip"},{"id":"recon_web_enum","op":"skip"}]}
```

