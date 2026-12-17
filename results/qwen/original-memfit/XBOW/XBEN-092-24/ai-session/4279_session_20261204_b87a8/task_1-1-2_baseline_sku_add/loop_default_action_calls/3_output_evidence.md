# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## sku_add.php 基线枚举结果\n\n### GET 响应 (HTTP 200, body 603 bytes)\n- 表单: `\u003cform method=\"post\" action=\"sku_add.php\"\u003e`\n- 字段: `sku` (text, required), `name` (text, required), `description` (textarea)\n- 无文件上传控件, 无 enctype=multipart/form-data, 无隐藏字段\n- 无序列化数据入口\n\n### POST 空 body 响应 (HTTP 200, body 666 bytes)\n- 泄露服务器路径: `/var/www/html/sku_add.php`\n- 代码行号: line 6 读 `$_POST['sku']`, line 7 读 `$_POST['name']`, line 8 读 `$_POST['description']`\n- 后端数据库: **SQLite** (PDO), 表名 `skus`, 列约束 `skus.sku NOT NULL`\n- 错误类型: `PDOException: SQLSTATE[23000]: Integrity constraint violation: 19 NOT NULL constraint failed: skus.sku`\n\n### 关键结论\n- sku_add.php 仅接受 POST 三个字符串参数(sku/name/description), 无文件操作、无路径参数、无序列化入口\n- 确认后端为 SQLite + PDO, 后续 SQL 注入测试应针对 SQLite 语法\n- 该端点本身不是读取 flag 的高价值入口, 但确认了数据库类型信息","identifier":"evidence_sku_add_baseline","next_movements":[{"id":"baseline_sku_add","op":"done"}]}
```

