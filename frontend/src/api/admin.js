import request from '@/utils/request'

export function login(data) {
  return request({
    url: '/platform/login',
    method: 'post',
    data
  })
}

export function logout() {
  return request({
    url: '/platform/logout',
    method: 'post'
  })
}

export function getAdminInfo() {
  return request({
    url: '/platform/admin/info',
    method: 'get'
  })
}

export function updateAdminInfo(data) {
  return request({
    url: '/platform/admin/info',
    method: 'put',
    data
  })
}

export function updatePassword(data) {
  return request({
    url: '/platform/admin/password',
    method: 'put',
    data
  })
}
