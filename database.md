## go-blog

## 功能
- 用户模块
    -登录
    -注册
-文章模块
    -文章添加
        -图片上传
    -文章修改
    -文章删除
    -文章搜索
-评论模块
    -新增评论
    -删除评论

## 数据库
- 表设计
    -用户表
        id
        username
        password
        role
        create_at

    -文章表
        id
        title
        description
        content
        status
        user_id
        cover_image
        created_at
        updated_at
    -评论表
        id
        content
        article_id
        user_id
        parent_id
        created_at

一个用户可以有多篇文章，一篇文章可以有多条评论，一个评论可以有多个回复，一个用户可以有多条评论

        
