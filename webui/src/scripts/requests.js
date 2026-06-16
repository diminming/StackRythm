import axios from 'axios';

const instance = axios.create({
    baseURL: 'http://localhost:5173/api_v1',
    timeout: 10000,
});

instance.interceptors.request.use(
  function (config) {
    console.log('Request Interceptor:', config);
    return config;
  },
  function (error) {
    console.log('Request Interceptor Error:', error);
    return Promise.reject(error);
  }
);

instance.interceptors.response.use(
  function (response) {
    console.log('Response Interceptor:', response);
    return response;
  },
  function (error) {
    console.log('Response Interceptor Error:', error);
    return Promise.reject(error);
  }
);

export {
    instance
};