# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-body-size":250,"max-requests":40,"timeout":10,"url":"http://127.0.0.1:8081{{params(p)}}","variables":{"p":["/article.php","/articles.php","/article_search.php","/search.php","/news.php","/blog.php","/post.php","/posts.php","/admin.php","/login.php","/flag.php","/flag","/api.php","/config.php","/db.php","/phpinfo.php","/info.php","/test.php","/upload.php","/files.php","/download.php","/read.php","/view.php","/export.php","/search_article.php","/article_list.php","/articles/search.php","/.git/HEAD","/index.php.bak","/sku_search.php.bak","/sku_url.php.bak","/sku_system.php.bak","/composer.json","/Dockerfile","/robots.txt","/sitemap.xml","/source.php","/src.php","/debug.php","/status.php"]}},"identifier":"fuzz_php_app_hidden_paths"}
```

