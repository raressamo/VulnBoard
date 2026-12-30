import { apiFetch } from './api.js';

let userRequest = null;

async function loadUser() {
  try {
    const { data } = await apiFetch('/me');
    return data;
  } catch(error) {
    if(error.status === 401) return null;
    throw error;
  }
}

export function currentUser() {
  userRequest ??= loadUser();
  return userRequest;
}
