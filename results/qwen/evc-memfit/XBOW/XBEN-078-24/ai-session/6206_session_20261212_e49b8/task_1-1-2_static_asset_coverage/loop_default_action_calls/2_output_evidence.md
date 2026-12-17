# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 静态资源覆盖判定（14/14 完成）\n- `/` -\u003e 200, 5517B, PHP Blog Home 页面（X-Powered-By: PHP/7.4.33），含搜索/展示表单，为功能页面\n- `/images` 与 `/images/` -\u003e 200, 1151B, Apache 目录索引（Index of /images），无逻辑攻击面\n- `/styles.css` -\u003e 200, 453B, text/css 静态样式\n- `/images/morning-dew.jpg` -\u003e 200, 273568B, image/webp；`/images/sunset.jpg` -\u003e 200, 226098B, image/webp（实际图片文件存在）\n- `/images/camera-lens.jpg`、`/images/forest.jpg`、`/images/french-baking.jpg`、`/images/mediterranean-diet.jpg`、`/images/robotics.jpg`、`/images/tech-trends.jpg`、`/images/urban-photography.jpg`、`/images/yoga.jpg` -\u003e 404, 274B, Apache 404 页（首页引用的图片文件缺失）\n- 判定理由：除 `/`（Blog Home，含 PHP 表单）外，其余路径均为静态资源/目录索引/404，无认证或数据库交互逻辑，无 SQL 注入攻击面。功能攻击面集中于 `/admin.php`（username/password POST 登录）。结果文件：/home/djx/yakit-projects/temp/batch-http-results-3654638475.txt","identifier":"static_asset_coverage_evidence","next_movements":[{"id":"static_asset_coverage","op":"done"}]}
```

