import axios from 'axios';

// Create Axios instance
const request = axios.create({
  baseURL: '/api/tickets',
  timeout: 5000
});

// Request interceptor to inject X-Role and X-User
request.interceptors.request.use(
  config => {
    // Read from localStorage with defaults
    const role = localStorage.getItem('currentRole') || 'Employee';
    const user = localStorage.getItem('currentUser') || 'Alice';
    
    config.headers['X-Role'] = role;
    config.headers['X-User'] = user;
    
    return config;
  },
  error => {
    return Promise.reject(error);
  }
);

// Response interceptor to unwrap data
request.interceptors.response.use(
  response => {
    return response.data;
  },
  error => {
    // Optionally handle generic errors like network disconnect or 401
    return Promise.reject(error);
  }
);

export default request;
