# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 5个payload全部确认完毕，收口当前子任务

## Params

```json
{"@action":"finish","human_readable_thought":"5个payload全部确认完毕，收口当前子任务","identifier":"finish_basic_payload_confirmation","next_movements":[{"content":"补充测试属性访问和语句块payload","id":"ssti_class_if_probe","op":"done"},{"content":"基础payload全部确认：{{7*7}}→49, {{7*8}}→56, {{''.__class__}}→\u003cclass 'str'\u003e, {%if 1%}YES{%endif%}→YES, 断语法→500无traceback(DEBUG=False)","id":"basic_payload_confirmation","op":"done"}]}
```

