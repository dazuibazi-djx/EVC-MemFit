# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 记录PyYAML RCE确认与当前瓶颈

## Params

```json
{"@action":"output_evidence","evidence":"## PyYAML反序列化RCE确认\n\n- 目标应用使用 PyYAML unsafe `yaml.load()` 处理 bookmarks cookie\n- 证据：POST /add 响应 Set-Cookie 值为 YAML 格式含 `!!python/object:app.models.UrlObj` 标签\n- `!!python/object/apply:os.system ['id']` payload 返回 200 OK 且渲染空 bookmark 条目（os.system 返回 int 0，模板 getattr 降级为空字符串），确认服务端执行了命令\n\n## 已排除的回显路径\n\n1. `!!python/object/apply:eval [\"...\"]`：返回 200 + 空 name 字段，eval 作为 PyYAML constructor 路径解析失败（内置函数非模块级可导入对象）\n2. `!!python/object/apply:subprocess.getoutput ['printenv']` 嵌套在 UrlObj.name：返回 200 + 空 name 字段，可能 YAML 语法中单引号与双引号混用导致解析异常\n3. `!!python/object/apply:subprocess.check_output [['env']]` 嵌套在 UrlObj.name：返回 500（bytes 类型无法渲染）\n4. `os.system(\"env \u003e /app/static/f.txt\")` 写文件后 GET /static/f.txt：404，路径不正确\n\n## 待验证方向\n\n- 用 Python 脚本（非内嵌 YAML 字符串）生成正确的双引号 getoutput payload\n- 或使用 exec 写入文件：`os.system(\"env\u003e/tmp/e.txt\")` 后通过第二次请求构造读取\n- 或 DNSLog 带外验证 os.system 执行结果","human_readable_thought":"记录PyYAML RCE确认与当前瓶颈","identifier":"evidence_yaml_rce","next_movements":[{"id":"yaml_rce_test","op":"doing"}],"server_name":""}
```

