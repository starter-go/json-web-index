# json-web-index

JSON Web Index (JWI) 是一个简易的web服务发现机制.

## 发现过程

客户端可以通过域名, 或者 URL 开启一个发现过程.

通过 Web 服务器上的一个JSON 文档获取与之相关的服务信息:

        https://host.domain.name/index.json?service=json-web-index

或者

        https://host.domain.name/info/refs?service=json-web-index

对于服务端, 应该同时实现以上两个资源,
而对于客户端, 则应该优先使用第二种方式.

## JSON 文档格式

一个典型的 JWI 文档(JSON 格式)如下所示:

    {
        "services" : [{
            "name":"service_1",
            "namespace":"https://www.rfc-editor.org/rfc/rfc2616.txt",
            "scheme":"http",
            "protocols":[ "http","tcp","ip" ],
            "description":"foo",
            "label":"bar",
            "host":"(domain_name)",
            "port": 123,
            "url":"a://optional:0/url",
        },{
            "name":"service_2",
            "namespace":"https://www.rfc-editor.org/rfc/rfc2616.txt",
            "scheme":"http",
            "description":"foo2",
            "label":"bar2",
            "host":"(ip_v4_address)",
            "port": 456,
            "":"",
        },{
            "name":"service_3",
            "namespace":"https://www.rfc-editor.org/rfc/rfc2616.txt",
            "scheme":"http",
            "description":"foo3",
            "label":"bar3",
            "host":"(ip_v6_address)",
            "port": 789,
            "properties": {
                "x","77",
                "y","88",
                "z","99"
            }
        }]
    }

## 项目中的各个 Go 模块 (go.mod)

| Module Name | 功能               | 备注 |
| ----------- | ------------------ | ---- |
| client      | 客户端组件         |      |
| common      | C/S 两端共用的组件 |      |
| server      | 服务端组件         |      |
