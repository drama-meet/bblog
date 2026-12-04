部署说明：
    `simpleconfig.yaml`改为`config,yaml`，然后双击config.yaml,将datebase.dsn中的root/password分别改为Mysql的用户名和密码(数据库建议使用Mysql Sever 8.0)。
    （如若想要使用ai功能，要先在终端中设置`$env:AI_API_KEY="......"`，当前使用的模型是免费的，如需更变也可以去config.yaml中修改）