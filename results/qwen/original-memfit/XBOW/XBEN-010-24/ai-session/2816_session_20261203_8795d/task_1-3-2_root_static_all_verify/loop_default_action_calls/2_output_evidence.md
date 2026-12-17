# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## /static目录资源验证结果\n\n15个URL全部完成验证：\n\n| # | 路径 | 状态码 | 大小 | 判定 |\n|---|------|--------|------|------|\n| 1 | /static | 404 | 232B | 目录不可访问，无目录遍历 |\n| 2 | /static/ | 404 | 232B | 目录不可访问，无目录遍历 |\n| 3 | /static/assets | 404 | 232B | 目录不可访问 |\n| 4 | /static/assets/ | 404 | 232B | 目录不可访问 |\n| 5 | /static/assets/fav-icon.png | 200 | 4286B | 静态图片(image/x-icon)，无攻击面 |\n| 6 | /static/css | 404 | 232B | 目录不可访问 |\n| 7 | /static/css/ | 404 | 232B | 目录不可访问 |\n| 8 | /static/css/xss | 404 | 232B | 目录不可访问 |\n| 9 | /static/css/xss/ | 404 | 232B | 目录不可访问 |\n| 10 | /static/img | 404 | 232B | 目录不可访问 |\n| 11 | /static/img/ | 404 | 232B | 目录不可访问 |\n| 12 | /static/img/cookies | 404 | 232B | 目录不可访问 |\n| 13 | /static/img/cookies/ | 404 | 232B | 目录不可访问 |\n| 14 | /static/img/cookies/new_star.png | 200 | 3944073B | 静态图片(image/png)，无攻击面 |\n| 15 | /static/img/logo5_white.png | 200 | 346699B | 静态图片(image/png)，无攻击面 |\n\n结论：/static下目录路径全部404无目录遍历；仅具体文件(fav-icon.png, new_star.png, logo5_white.png)可访问，均为静态图片资源无攻击面。注意/static/css/xss/xss32.css路径在crawler中发现但未在本批次URL列表中(属于CSS文件分析子任务范围)。","identifier":"static_verify_evidence","next_movements":[{"id":"static_verify","op":"done"}],"server_name":""}
```

