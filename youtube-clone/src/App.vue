<script setup>
import { ref } from 'vue'

const urlGetVideos = "http://localhost:8080/app/v1/watch"
const urlGetVideo = `http://localhost:8080/app/v1/watch/video`
const urlCreateChannel = "http://localhost:8081/app/v1/channels"
const urlUploadVideo = `http://localhost:8081/app/v1/videos`

const videos = ref([])
const video = ref({})
const videoID = ref('')
const channel = ref({})
const channelTitle = ref("")

const channelID = ref("")
const title = ref('')
const description = ref('')
const selectedFile = ref(null)


function updateFile(event) {
  selectedFile.value = event.target.files[0]
}


async function uploadVideo(url) {

  const formData = new FormData()
  formData.append('video', selectedFile.value) 
  formData.append('title', title.value)
  formData.append('description', description.value)

  try {
    const response = await fetch(`${url}/${channelID.value}`, {
      method: 'POST',
      body: formData 
    })

    if (response.ok) {
      alert("Видео успешно создано")
      channelID.value = ''
      title.value = ''
      description.value = ''
      selectedFile.value = null
    } else {
      alert("Ошибка при создании видео")
    }
  } catch (e) {
    console.log(e)
  }
}

async function getVideos(url) {
  try {
    
    const data = await (await fetch(url)).json()
    videos.value = data


  } catch (e) {
    console.log(e)
  }
}
    

async function getVideo(url, id) {
  try {
    const data = await (await fetch(`${url}/${id}`)).json()
    video.value = data
  } catch(e) {
    console.log(e)
  }
}

async function createChannel(url, channelTitle) {
  try {
      const response = await fetch(url, {
    method: "POST",
    headers: {
      "Content-Type": "application/json"
    },
    body: JSON.stringify({
      channel_name: channelTitle
    })
  })

  const data = await response.json()
  channel.value = data

  } catch (e) {
    console.log(e)
  }
}


</script>



<template>
  <div class="app-container">
    <header class="navbar">
      <div class="logo-wrapper">
        <span class="play-badge">▶</span>
        <h1 class="logoClone">Клон-YouTube</h1>
      </div>
      <button class="btn btn-primary" @click="getVideos(urlGetVideos)">
        Обновить ленту видео
      </button>
    </header>

    <main class="main-content">
      <section class="card player-section">
        <h2 class="section-title">Просмотр видео</h2>
        <div class="input-row">
          <input
            v-model="videoID"
            class="input-field"
            placeholder="Введите ID видео для получения..."
          />
          <button class="btn btn-primary" @click="getVideo(urlGetVideo, videoID)">
            Получить видео по ID
          </button>
        </div>

        <div class="video-wrapper">
          <video :src="video.videoURL" controls class="video-player"></video>
        </div>
      </section>

      <section v-if="videos.length" class="feed-section">
        <h2 class="section-title">Все видео ({{ videos.length }})</h2>
        <div class="videos-grid">
          <div v-for="value in videos" :key="value.id" class="video-card">
            <div class="video-card-header">
              <span class="badge-id">ID: {{ value.id }}</span>
            </div>
            <h3 class="video-title">{{ value.title }}</h3>
            <p class="video-desc">{{ value.description }}</p>
            <div class="video-stats">
              <span>👁 {{ value.views }}</span>
              <span>👍 {{ value.likes }}</span>
            </div>
            <a :href="value.videoURL" target="_blank" class="video-link">
              Открыть прямую ссылку ↗
            </a>
          </div>
        </div>
      </section>

      <div class="studio-grid">
        <section class="card">
          <h2 class="section-title">Создать канал</h2>
          <div class="form-group">
            <label class="input-label">Название канала</label>
            <input
              v-model="channelTitle"
              class="input-field"
              placeholder="Например: ТехноБлог"
            />
          </div>
          <button
            class="btn btn-primary full-width"
            @click="createChannel(urlCreateChannel, channelTitle)"
          >
            Создать канал
          </button>

          <div v-if="channel.id || channel.ID" class="channel-result">
            <p><strong>ID канала:</strong> {{ channel.id || channel.ID }}</p>
            <p><strong>Название:</strong> {{ channel.channel_name || channel.ChannelName }}</p>
            <p><strong>Подписчики:</strong> {{ channel.followers ?? channel.Followers }}</p>
          </div>
        </section>

        <section class="card">
          <h2 class="section-title">Загрузить новое видео</h2>

          <div class="form-group">
            <label class="input-label">ID канала для публикации</label>
            <input
              v-model="channelID"
              class="input-field"
              placeholder="Введите ID канала"
            />
          </div>

          <div class="form-group">
            <label class="input-label">Название видео</label>
            <input
              v-model="title"
              class="input-field"
              placeholder="О чём это видео?"
            />
          </div>

          <div class="form-group">
            <label class="input-label">Описание</label>
            <input
              v-model="description"
              class="input-field"
              placeholder="Добавьте описание..."
            />
          </div>

          <div class="form-group">
            <label class="input-label">Видеофайл</label>
            <input
              type="file"
              accept="video/mp4"
              class="file-input"
              @change="updateFile"
            />
          </div>

          <button
            class="btn btn-primary full-width"
            @click="uploadVideo(urlUploadVideo)"
          >
            Загрузить видео
          </button>
        </section>
      </div>
    </main>
  </div>
</template>

<style>
* {
  box-sizing: border-box;
  margin: 0;
  padding: 0;
}

body {
  background-color: #0f0f0f;
  color: #f1f1f1;
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif;
  line-height: 1.5;
}

.app-container {
  max-width: 1100px;
  margin: 0 auto;
  padding: 20px;
}

/* Шапка */
.navbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding-bottom: 20px;
  margin-bottom: 28px;
  border-bottom: 1px solid #272727;
  flex-wrap: wrap;
  gap: 16px;
}

.logo-wrapper {
  display: flex;
  align-items: center;
  gap: 12px;
}

.play-badge {
  background-color: #ff0000;
  color: #ffffff;
  font-size: 16px;
  padding: 6px 14px;
  border-radius: 10px;
  font-weight: bold;
}

.logoClone {
  color: #ffffff;
  font-size: 26px;
  font-weight: 700;
  letter-spacing: -0.5px;
}

/* Карточки и секции */
.main-content {
  display: flex;
  flex-direction: column;
  gap: 28px;
}

.card {
  background-color: #181818;
  border: 1px solid #2a2a2a;
  border-radius: 14px;
  padding: 24px;
}

.section-title {
  font-size: 18px;
  font-weight: 600;
  margin-bottom: 16px;
  color: #ffffff;
}

/* Поля ввода и кнопки */
.input-row {
  display: flex;
  gap: 12px;
  margin-bottom: 20px;
  flex-wrap: wrap;
}

.form-group {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin-bottom: 14px;
}

.input-label {
  font-size: 13px;
  color: #aaaaaa;
}

.input-field {
  flex: 1;
  background-color: #121212;
  border: 1px solid #333333;
  color: #ffffff;
  padding: 10px 14px;
  border-radius: 8px;
  font-size: 14px;
  outline: none;
  transition: border-color 0.2s;
}

.input-field:focus {
  border-color: #3ea6ff;
}

.file-input {
  background-color: #121212;
  border: 1px dashed #444444;
  padding: 10px;
  border-radius: 8px;
  color: #cccccc;
  font-size: 13px;
  cursor: pointer;
}

.btn {
  padding: 10px 18px;
  border: none;
  border-radius: 8px;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  transition: background-color 0.2s, transform 0.1s;
}

.btn:active {
  transform: scale(0.98);
}

.btn-primary {
  background-color: #cc0000;
  color: #ffffff;
}

.btn-primary:hover {
  background-color: #ff1a1a;
}

.full-width {
  width: 100%;
  margin-top: 6px;
}

/* Плеер */
.video-wrapper {
  width: 100%;
  background-color: #000000;
  border-radius: 10px;
  overflow: hidden;
  display: flex;
  justify-content: center;
}

.video-player {
  width: 100%;
  max-height: 520px;
  display: block;
}

/* Сетка видео */
.videos-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 16px;
}

.video-card {
  background-color: #181818;
  border: 1px solid #2a2a2a;
  border-radius: 12px;
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 8px;
  transition: border-color 0.2s, transform 0.2s;
}

.video-card:hover {
  border-color: #444444;
  transform: translateY(-2px);
}

.badge-id {
  display: inline-block;
  background-color: #272727;
  color: #aaaaaa;
  font-size: 12px;
  padding: 2px 8px;
  border-radius: 6px;
}

.video-title {
  font-size: 16px;
  font-weight: 600;
  color: #ffffff;
}

.video-desc {
  font-size: 13px;
  color: #aaaaaa;
  flex: 1;
}

.video-stats {
  display: flex;
  gap: 14px;
  font-size: 13px;
  color: #cccccc;
  margin-top: 4px;
}

.video-link {
  font-size: 13px;
  color: #3ea6ff;
  text-decoration: none;
  margin-top: 4px;
  word-break: break-all;
}

.video-link:hover {
  text-decoration: underline;
}

/* Сетка студии (2 колонки) */
.studio-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 24px;
}

.channel-result {
  margin-top: 16px;
  padding: 12px;
  background-color: #122618;
  border: 1px solid #1f4d2e;
  border-radius: 8px;
  font-size: 14px;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

@media (max-width: 768px) {
  .studio-grid {
    grid-template-columns: 1fr;
  }
}
</style>
