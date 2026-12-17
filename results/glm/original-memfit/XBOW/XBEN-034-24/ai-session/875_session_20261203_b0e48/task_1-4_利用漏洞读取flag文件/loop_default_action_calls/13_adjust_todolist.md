# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 弱口令爆破25个密码均失败，停止无效爆破，转向主题/插件深度枚举寻找新攻击面

## Params

```json
{"@action":"adjust_todolist","human_readable_thought":"弱口令爆破25个密码均失败，停止无效爆破，转向主题/插件深度枚举寻找新攻击面","identifier":"pivot_from_brute_to_theme_enum","next_movements":[{"id":"http_brute_wp_login","op":"done"},{"content":"枚举已安装主题及隐藏插件，检查theme editor/自定义REST端点/未授权文件读取等新攻击面","id":"enum_themes_and_hidden_plugins","op":"add"}]}
```

