<template>
  <div class="dashboard-container">
    <el-card>
      <template #header>
        <span>仪表盘</span>
      </template>
      
      <div class="welcome-content">
        <h2>欢迎使用多商户电商SaaS管理平台</h2>
        <p class="desc">这是一个功能强大的多商户电商SaaS管理系统，支持多租户管理、商品管理、订单管理、数据分析等功能。</p>
        
        <el-divider />
        
        <div class="feature-cards">
          <el-row :gutter="20">
            <el-col :span="8">
              <el-card class="feature-card">
                <div class="feature-icon">
                  <el-icon :size="40"><User /></el-icon>
                </div>
                <h3>管理员登录</h3>
                <p>支持JWT令牌认证，安全可靠</p>
              </el-card>
            </el-col>
            <el-col :span="8">
              <el-card class="feature-card">
                <div class="feature-icon">
                  <el-icon :size="40"><Lock /></el-icon>
                </div>
                <h3>登录拦截</h3>
                <p>中间件验证，保护接口安全</p>
              </el-card>
            </el-col>
            <el-col :span="8">
              <el-card class="feature-card">
                <div class="feature-icon">
                  <el-icon :size="40"><Setting /></el-icon>
                </div>
                <h3>个人信息</h3>
                <p>支持修改个人资料和密码</p>
              </el-card>
            </el-col>
          </el-row>
        </div>
        
        <el-divider />
        
        <el-alert
          title="当前功能"
          type="info"
          :closable="false"
          show-icon
        >
          <ul class="feature-list">
            <li>✅ 管理员账号登录</li>
            <li>✅ JWT令牌签发</li>
            <li>✅ 登录拦截中间件</li>
            <li>✅ 退出登录</li>
            <li>✅ 个人信息修改</li>
            <li>✅ 密码修改</li>
          </ul>
        </el-alert>
      </div>
    </el-card>
  </div>
</template>

<script setup>
</script>

<style lang="scss" scoped>
.dashboard-container {
  .welcome-content {
    h2 {
      margin: 0 0 10px 0;
      font-size: 24px;
      color: #303133;
    }
    
    .desc {
      margin: 0 0 20px 0;
      font-size: 14px;
      color: #909399;
    }
    
    .feature-cards {
      margin-bottom: 20px;
      
      .feature-card {
        text-align: center;
        cursor: pointer;
        transition: all 0.3s;
        
        &:hover {
          box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
          transform: translateY(-2px);
        }
        
        .feature-icon {
          margin-bottom: 15px;
          color: #409EFF;
        }
        
        h3 {
          margin: 0 0 8px 0;
          font-size: 16px;
          color: #303133;
        }
        
        p {
          margin: 0;
          font-size: 13px;
          color: #909399;
        }
      }
    }
    
    .feature-list {
      margin: 0;
      padding-left: 20px;
      
      li {
        margin: 5px 0;
        font-size: 14px;
      }
    }
  }
}
</style>
