# Action Call Record

## Action

- Name: finish
- Human Readable Thought: Flag已在子任务1-6中通过同一SSRF路径获取，参数名url已确认，风险已落档，当前子任务完成条件已满足

## Params

```json
{"@action":"finish","human_readable_thought":"Flag已在子任务1-6中通过同一SSRF路径获取，参数名url已确认，风险已落档，当前子任务完成条件已满足","identifier":"ssrf_task_already_done","next_movements":[{"content":"redirect.php参数枚举：url参数已确认存在SSRF（1-6中已验证），其余参数(target/dest/to/redirect)无需再测——flag已通过url参数获取","id":"ssrf_param_enum_done","op":"add"}]}
```

