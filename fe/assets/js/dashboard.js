let modal;

$(function () {
  modal = new bootstrap.Modal('#itemModal');
  loadItems();
});

function loadItems() {
  apiAjax({
    url: 'http://localhost:8080/api/v1/items',
    method: 'GET',
    success: res => {
      $('#items').empty();

      res.body.forEach(item => {
        $('#items').append(`
          <tr>
            <td>${item.ID}</td>
            <td>${item.Name}</td>
            <td>${item.Stock}</td>
            <td>${item.Price.toLocaleString()}</td>
            <td>
              <button class="btn btn-warning btn-sm edit" data-id='${JSON.stringify(item)}'>Edit</button>
              <button class="btn btn-danger btn-sm delete" data-id="${item.ID}">Delete</button>
            </td>
          </tr>
        `);
      });
    }
  });
}


$('#addItem').click(() => {
  $('#modalTitle').text('Add Item');
  $('#itemId').val('');
  $('#itemName,#itemStock,#itemPrice').val('');
  modal.show();
});

$('#items').on('click', '.edit', function () {
  const item = JSON.parse($(this).attr('data-id'));

  $('#modalTitle').text('Edit Item');
  $('#itemId').val(item.ID);
  $('#itemName').val(item.Name);
  $('#itemStock').val(item.Stock);
  $('#itemPrice').val(item.Price);
  modal.show();
});

$('#saveItem').click(() => {
  const id = $('#itemId').val();
  const payload = JSON.stringify({
    name: $('#itemName').val(),
    stock: Number($('#itemStock').val()),
    price: Number($('#itemPrice').val())
  });

  apiAjax({
    url: id
      ? `http://localhost:8080/api/v1/items/${id}`
      : `http://localhost:8080/api/v1/items`,
    method: id ? 'PUT' : 'POST',
    data: payload,
    success: () => {
      modal.hide();
      loadItems();
    }
  });
});

$('#items').on('click', '.delete', function () {
  const id = $(this).data('id');
  if (!id) return;

  Swal.fire({
    title: 'Yakin hapus Item?',
    icon: 'warning',
    showCancelButton: true,
    confirmButtonText: 'Hapus',
    cancelButtonText: 'Batal'
  }).then(r => {
    if (!r.isConfirmed) return;

    apiAjax({
      url: `http://localhost:8080/api/v1/items/${id}`,
      method: 'DELETE',
      success: () => {
        Swal.fire('Deleted', 'Item berhasil dihapus', 'success');
        loadSuppliers();
      }
    });
  });
});

$('#logout').click(function () {
  localStorage.removeItem('token');
  window.location.href = 'login.html';
});
