# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 所有标签语法payload含ASCII花括号，task1-14已证实黑名单阻断，执行必产出相同NEGATIVE

## Params

```json
{"@action":"finish","human_readable_thought":"所有标签语法payload含ASCII花括号，task1-14已证实黑名单阻断，执行必产出相同NEGATIVE","identifier":"tag_ssti_blocked_by_brace_filter","next_movements":[{"content":"{% now %}/{% if %}/{{request.user}}均含ASCII{，被task1-14花括号黑名单阻断，与{{7*7}}同一机制，无需重复执行","id":"tag_syntax_redundant","op":"add"},{"content":"{% now %}/{% if %}/{{request.user}}均含ASCII{，被task1-14花括号黑名单阻断，与{{7*7}}同一机制，无需重复执行","id":"tag_syntax_redundant","op":"done"}]}
```

