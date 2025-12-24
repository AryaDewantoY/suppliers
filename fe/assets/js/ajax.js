function apiAjax(options) {
  const token = localStorage.getItem('token');

  console.log('Token yang akan dikirim:', token);

  if (!token || token === 'undefined') {
    localStorage.removeItem('token');
    window.location.href = 'login.html';
    return;
  }

  $.ajax({
    url: options.url,
    method: options.method || 'GET',
    data: options.data || null,
    contentType: 'application/json',
    headers: {
      Authorization: `Bearer ${token}` 
    },
    success: options.success,
    error: function (xhr) {
      console.error('Request failed:', xhr.status, xhr.responseText);

      if (xhr.status ===  401) {
        localStorage.removeItem('token');
        Swal.fire(
          'Session Expired',
          'Silakan login kembali',
          'warning'
        ).then(() => {
          window.location.href = 'login.html';
        });
      } else {
        Swal.fire('Error', 'Server Error', 'error');
      }
    }
  });
}
