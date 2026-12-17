# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 确认第7-12行无外部输入，输出证据收口

## Params

```json
{"@action":"output_evidence","evidence":"## 新增事实：post.php 第7-12行逻辑确认\n\n### 观测\n对 /post.php 执行了以下输入通道测试，全部返回与基线一致或\"Post not found\"(22 bytes)响应，无任何差异化行为：\n\n| 输入通道 | Payload | 响应 | 结论 |\n|---------|---------|------|------|\n| $_GET['id'] 换行符 | id=EternalBlue%0a | 22B \"Post not found\" | 换行作为文件名一部分，file_exists失败 |\n| $_GET['id'] 回车符 | id=EternalBlue%0d | 22B \"Post not found\" | 同上 |\n| Cookie 头 | Cookie: page=php://filter/... | 7600B 正常文章 | Cookie不被读取 |\n| 自定义头 | X-Test: php://filter/... | 7600B 正常文章 | 自定义头不被读取 |\n| $_POST['id'] | POST body id=EternalBlue | 22B \"Post not found\" | $_POST不被使用 |\n| $_FILES['file']['name'] | multipart filename=php://filter/... | 22B \"Post not found\" | $_FILES不被使用 |\n| base64编码id | id=Li4vLi4vZmxhZw== | 22B \"Post not found\" | 无base64_decode逻辑 |\n\n### 控制含义\npost.php第7-12行为纯逻辑分支（可能是strlen检查、trim、或空行），不读取任何外部输入源（$_COOKIE/$_SERVER/$_POST/$_FILES/自定义头均无效）。唯一的数据流路径为 $_GET['id'] → line6 preg_match → line13 file_exists(\"posts/\".$id.\".php\")，中间无分支跳转或额外包含点。","human_readable_thought":"确认第7-12行无外部输入，输出证据收口","identifier":"evidence_lines7to12_logic","next_movements":[{"id":"task_1_12_preg_match_logic","op":"done"}],"server_name":""}
```

