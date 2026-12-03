# HTTP-Контракты

1) GET /app/v1/watch

* Watch отправляет запрос в Studio: GET /videos

``` json
    Request: None

        Response: 
    [
    {
        "id": 2,
        "channel_id": 1,
        "title": "Самое популярное видео",
        "description": "Описание",
        "views": 1500000,
        "likes": 85000
    },
    {
        "id": 1,
        "channel_id": 1,
        "title": "Мой первый влог",
        "description": "Описание ролика",
        "views": 120,
        "likes": 15
    }
    ]
```

2) GET app/v1/watch/{channel_id}

* Watch отправляет запрос в Studio: GET /videos/{channel_id}

``` json
    Request: None

    Response: [
    {
        "id": 1,
        "channel_id": 1,
        "title": "Мой первый влог",
        "description": "Описание ролика",
        "views": 120,
        "likes": 15
    }
    ]
```

3) GET app/v1/watch/{channel_id}/{video_id} 

* Watch отправляет запрос в Studio: GET /videos/{channel_id}/{video_id}

``` json 
    Request: None

    Response: 
    {
    "id": 1,
    "channel_id": 1,
    "title": "Мой первый влог",
    "description": "Описание ролика",
    "views": 120,
    "likes": 15
    }
```

4) POST app/v1/watch/likes/{channel_id}/{video_id}

* Watch отправляет запрос в Studio: POST /videos/like/{video_id}

``` json
    Request: None

    Response: 
    {
        "success": true
    }  
``` 

5) POST app/v1/watch/subscribe/{channel_id}

* Watch отправляет запрос в Studio: POST /channels/subscribe/{channel_id}

``` json
    Request: None

    Response: 

    {
        "success": true
    }
```


6) POST /channels - Создать канал

        ```sql
        Request:
        {
            "channel_name": "MisterBist"
        }

        Response: 201 OK
        {
            "id": 1,
            "channel_name": "MisterBist",
            "followers":, 50000000
        }
        ```
7) POST /channels/subscribe/channel_id - подписаться на канал 

    ```sql 
        Request: None

        Response: 201 Created
    ```

8) DELETE /channels/channel_id - Удалить канал

    Request: None
    Response: 204 No content



9) POST /videos/channel_id - создать видео на определенном канале
    ```sql
    Request 
    {
        "title": "title",
        "description": "description"
    }

    Response: 201 Created {
        "id": 1,
        "title": "title",
        "description": "description",
        "views":, 0,
        "likes":, 0
    }
    ```
10) POST /videos/like/video_id - ставит лайк на видео 

    ``` sql 
        Request: None
        Response: 201 Created
    ```

11) GET /videos/video_id - отдает пользователю определенное видео на определенном канале

    ```sql
    Request: None

    Response: 200 OK {
    "id": 1,
    "channel_id": 1,
    "title": "title",
    "description": "description",
    "views": 0,
    "likes": 0
    }
    ```


12) GET /channels/{channel_id}/videos" - Получить все видео с канала

    ```sql
    Response: 200 OK
    [
    {
        "id": 1,
        "channel_id": 1,
        "title": "title",
        "description": "description",
        "views": 0,
        "likes": 0
    }
    ]
    ```

13) GET /videos - Лентва рекомендаций([]Video, все видео со всех каналов с сортировкой по просмотрам)

    ``` sql
    Request: None

    Response: 200 OK
    [
    {
        "id": 2,
        "channel_id": 1,
        "title": "Самое популярное видео",
        "description": "Описание",
        "views": 1500000,
        "likes": 85000
    },
    {
        "id": 1,
        "channel_id": 1,
        "title": "title",
        "description": "description",
        "views": 0,
        "likes": 0
    }
    ]
    ```


14) DELETE /videos/video_id - удаляет определенное видео на определенном канале
    
    ``` sql
        Response: None
        Request: 204 No content
    ```

