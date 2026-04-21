<!-- eslint-disable vue/multi-word-component-names -->
<template>
  <div class="dashboard-container">
    <el-row :gutter="20">
      <el-col :xs="24" :sm="12" :md="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-icon category-icon">
              <el-icon><Document /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.total_categories }}</div>
              <div class="stat-label">分类数量</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="24" :sm="12" :md="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-icon bank-icon">
              <el-icon><Collection /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.total_question_banks }}</div>
              <div class="stat-label">题库数量</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="24" :sm="12" :md="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-icon question-icon">
              <el-icon><List /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.total_questions }}</div>
              <div class="stat-label">题目数量</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="24" :sm="12" :md="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-icon user-icon">
              <el-icon><User /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.total_practice_count }}</div>
              <div class="stat-label">答题总数</div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top: 20px">
      <el-col :xs="24" :sm="12" :md="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-icon practice-icon">
              <el-icon><TrendCharts /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.today_practice_count }}</div>
              <div class="stat-label">今日练习</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="24" :sm="12" :md="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-icon correct-icon">
              <el-icon><CircleCheck /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.accuracy_rate }}%</div>
              <div class="stat-label">正确率</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="24" :sm="12" :md="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-icon wrong-icon">
              <el-icon><Warning /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.wrong_questions_count }}</div>
              <div class="stat-label">错题数量</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="24" :sm="12" :md="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-icon favorite-icon">
              <el-icon><Star /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.favorites_count }}</div>
              <div class="stat-label">收藏数量</div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top: 20px">
      <el-col :xs="24" :md="12">
        <el-card shadow="hover">
          <template #header>
            <span>快速开始</span>
          </template>
          <div class="quick-actions">
            <el-button type="primary">开始练习</el-button>
            <el-button type="success">浏览题库</el-button>
            <el-button type="warning">复习错题</el-button>
            <el-button type="info">查看收藏</el-button>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from "vue";
import {
  Document,
  Collection,
  List,
  User,
  TrendCharts,
  CircleCheck,
  Warning,
  Star,
} from "@element-plus/icons-vue";

const stats = ref({
  total_categories: 0,
  total_question_banks: 0,
  total_questions: 0,
  total_practice_count: 0,
  today_practice_count: 0,
  accuracy_rate: 0,
  wrong_questions_count: 0,
  favorites_count: 0,
});

onMounted(async () => {
});
</script>

<style scoped lang="scss">
.dashboard-container {
  padding: 20px;
  background-color: #f5f7fa;
  min-height: calc(100vh - 50px);
}

.stat-card {
  margin-bottom: 20px;

  .stat-content {
    display: flex;
    align-items: center;
    gap: 16px;
  }

  .stat-icon {
    width: 60px;
    height: 60px;
    border-radius: 12px;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 28px;
    color: #ffffff;
  }

  .category-icon {
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  }

  .bank-icon {
    background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
  }

  .question-icon {
    background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);
  }

  .user-icon {
    background: linear-gradient(135deg, #43e97b 0%, #38f9d7 100%);
  }

  .practice-icon {
    background: linear-gradient(135deg, #fa709a 0%, #fee140 100%);
  }

  .correct-icon {
    background: linear-gradient(135deg, #30cfd0 0%, #330867 100%);
  }

  .wrong-icon {
    background: linear-gradient(135deg, #ff9a9e 0%, #fecfef 100%);
  }

  .favorite-icon {
    background: linear-gradient(135deg, #ffecd2 0%, #fcb69f 100%);
  }

  .stat-info {
    .stat-value {
      font-size: 28px;
      font-weight: 700;
      color: #303133;
    }

    .stat-label {
      font-size: 14px;
      color: #909399;
      margin-top: 4px;
    }
  }
}

.quick-actions {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
}

.bank-stats-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.bank-stats-item {
  padding: 10px;
  background-color: #f5f7fa;
  border-radius: 6px;
}

.bank-stats-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 6px;
}

.bank-name {
  font-weight: 600;
  color: #303133;
}

.total-count {
  font-size: 12px;
  color: #606266;
}

.bank-stats-row {
  display: flex;
  justify-content: space-between;
  gap: 16px;
}

.bank-stats-detail,
.bank-user-stats {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
  flex-wrap: wrap;
}

.stats-label {
  color: #909399;
  font-weight: 500;
}

.bank-stats-detail span {
  color: #606266;
}

.bank-user-stats span {
  color: #606266;
}

.bank-user-stats .done {
  color: #67c23a;
}

.bank-user-stats .undone {
  color: #909399;
}

.bank-user-stats .wrong {
  color: #f56c6c;
}
</style>
