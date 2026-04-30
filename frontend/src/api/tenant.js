import request from '@/utils/request'

export function createTenant(data) {
  return request({
    url: '/platform/tenant',
    method: 'post',
    data
  })
}

export function updateTenant(data) {
  return request({
    url: '/platform/tenant',
    method: 'put',
    data
  })
}

export function getTenantList(params) {
  return request({
    url: '/platform/tenant/list',
    method: 'get',
    params
  })
}

export function getTenantDetail(id) {
  return request({
    url: `/platform/tenant/${id}`,
    method: 'get'
  })
}

export function updateTenantStatus(data) {
  return request({
    url: '/platform/tenant/status',
    method: 'put',
    data
  })
}

export function deleteTenant(id) {
  return request({
    url: `/platform/tenant/${id}`,
    method: 'delete'
  })
}
