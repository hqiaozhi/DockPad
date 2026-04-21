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
            <el-button type="primary" @click="$router.push('/admin/practice')">
              开始练习
            </el-button>
            <el-button
              type="success"
              @click="$router.push('/admin/settings/question-banks')"
            >
              浏览题库
            </el-button>
            <el-button
              type="warning"
              @click="$router.push('/admin/wrong-questions')"
            >
              复习错题
            </el-button>
            <el-button type="info" @click="$router.push('/admin/favorites')">
              查看收藏
            </el-button>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="24" :md="12">
        <el-card shadow="hover">
          <template #header>
            <span>题库分类</span>
          </template>
          <el-table :data="categories" v-loading="loadingCategories" stripe>
            <el-table-column prop="name" label="分类名称" />
            <el-table-column prop="code" label="编码" />
            <el-table-column label="题库数" width="100">
              <template #default="{ row }">
                {{ getQuestionBankCount(row.id) }}
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
      <el-col :xs="24" :md="12">
        <el-card shadow="hover">
          <template #header>
            <span>题库统计</span>
          </template>
          <div class="bank-stats-list">
            <div
              v-for="bank in questionBanks.slice(0, 5)"
              :key="bank.id"
              class="bank-stats-item"
            >
              <div class="bank-stats-header">
                <span class="bank-name">{{ bank.name }}</span>
                <span class="total-count"
                  >总题数: {{ bank.question_count }}</span
                >
              </div>
              <div
                class="bank-stats-row"
                v-if="bank.statistics || bank.user_stats"
              >
                <div v-if="bank.statistics" class="bank-stats-detail">
                  <span class="stats-label">题型:</span>
                  <span>单选 {{ bank.statistics.single_choice_count }}</span>
                  <span>多选 {{ bank.statistics.multiple_choice_count }}</span>
                  <span>判断 {{ bank.statistics.true_false_count }}</span>
                  <span>简答 {{ bank.statistics.short_answer_count }}</span>
                  <span>算法 {{ bank.statistics.algorithm_count }}</span>
                </div>
                <div v-if="bank.user_stats" class="bank-user-stats">
                  <span class="stats-label">统计:</span>
                  <span class="done"
                    >已做 {{ bank.user_stats.done_count }}</span
                  >
                  <span class="undone"
                    >未做 {{ bank.user_stats.undone_count }}</span
                  >
                  <span class="wrong"
                    >错题 {{ bank.user_stats.wrong_count }}</span
                  >
                </div>
              </div>
            </div>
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
import { getCategoriesAPI, type CategoryItem } from "@/api/category";
import { getQuestionBanksAPI, type QuestionBankItem } from "@/api/questionBank";
import { getQuestionsAPI } from "@/api/question";
import { getOverviewAPI } from "@/api/global";

const loadingCategories = ref(false);
const categories = ref<CategoryItem[]>([]);
const questionBanks = ref<QuestionBankItem[]>([]);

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
  await Promise.all([
    loadCategories(),
    loadQuestionBanks(),
    loadQuestions(),
    loadStats(),
  ]);
});

const loadCategories = async () => {
  loadingCategories.value = true;
  try {
    const res = await getCategoriesAPI();
    categories.value = res.list || [];
    stats.value.total_categories = res.list?.length || 0;
  } catch {
  } finally {
    loadingCategories.value = false;
  }
};

const loadQuestionBanks = async () => {
  try {
    const res = await getQuestionBanksAPI({ page_size: 100 });
    questionBanks.value = res.list || [];
    stats.value.total_question_banks = res.total || 0;
  } catch {}
};

const loadQuestions = async () => {
  try {
    const res = await getQuestionsAPI({ page_size: 1 });
    stats.value.total_questions = res.total || 0;
  } catch {}
};

const loadStats = async () => {
  try {
    const res = await getOverviewAPI();
    if (res) {
      stats.value = {
        total_categories: res.total_categories,
        total_question_banks: res.total_question_banks,
        total_questions: res.total_questions,
        total_practice_count: res.total_practice_count,
        today_practice_count: res.today_practice_count,
        accuracy_rate: res.accuracy_rate,
        wrong_questions_count: res.wrong_questions_count,
        favorites_count: res.favorites_count,
      };
    }
  } catch {}
};

const getQuestionBankCount = (categoryId: number) => {
  return questionBanks.value.filter((qb) => qb.category_id === categoryId)
    .length;
};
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
