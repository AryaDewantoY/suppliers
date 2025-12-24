const modal = new bootstrap.Modal(document.getElementById('supplierModal'));

loadSuppliers();

$('#btnAdd').click(() => {
  $('#modalTitle').text('Add Suplier');
  $('#supplierId').val('');
  $('#name,#email,#address').val('');
  modal.show();
});

$('#supplierTable').on('click', '.edit', function () {
  const item = JSON.parse($(this).attr('data-item'));

  $('#modalTitle').text('Edit Suplier');
  $('#supplierId').val(item.ID);
  $('#name').val(item.Name);
  $('#email').val(item.Email);
  $('#address').val(item.Address);
  modal.show();
});

$('#saveSupplier').click(() => {
  const id = $('#supplierId').val();
  const payload = JSON.stringify({
    name: $('#name').val(),
    email: $('#email').val(),
    address: $('#address').val()
  });
});

function loadSuppliers() {
  apiAjax({
    url: 'http://localhost:8080/api/v1/supliers',
    method: 'GET',
    success: res => {
      $('#supplierTable').empty();

      res.body.forEach(item => {
        $('#supplierTable').append(`
          <tr>
            <td>${item.Name}</td>
            <td>${item.Email}</td>
            <td>${item.Address}</td>
            <td>
              <button class="btn btn-warning btn-sm edit"
                data-item='${JSON.stringify(item)}'>Edit</button>
              <button class="btn btn-danger btn-sm delete"
                data-id="${item.ID}">Hapus</button>
            </td>
          </tr>
        `);
      });
    }
  });
}

$('#supplierTable').on('click', '.edit', function () {
  const item = JSON.parse($(this).attr('data-item'));

  $('#modalTitle').text('Edit Suplier');
  $('#supplierId').val(item.ID);
  $('#name').val(item.Name);
  $('#email').val(item.Email);
  $('#address').val(item.Address);

  modal.show();
});
$('#saveSupplier').click(() => {
  const id = $('#supplierId').val();

  const payload = JSON.stringify({
    name: $('#name').val(),
    email: $('#email').val(),
    address: $('#address').val()
  });

  if (!$('#name').val() || !$('#email').val()) {
    Swal.fire('Error', 'Nama dan Email wajib diisi', 'warning');
    return;
  }

  apiAjax({
    url: id
      ? `http://localhost:8080/api/v1/supliers/${id}`
      : `http://localhost:8080/api/v1/supliers`,
    method: id ? 'PUT' : 'POST',
    data: payload,
    success: () => {
      modal.hide();
      loadSuppliers();
      Swal.fire('Success', 'Suplier berhasil disimpan', 'success');
    }
  });
});


$('#supplierTable').on('click', '.delete', function () {
  const id = $(this).data('id');
  if (!id) return;

  Swal.fire({
    title: 'Yakin hapus suplier?',
    icon: 'warning',
    showCancelButton: true,
    confirmButtonText: 'Hapus',
    cancelButtonText: 'Batal'
  }).then(r => {
    if (!r.isConfirmed) return;

    apiAjax({
      url: `http://localhost:8080/api/v1/supliers/${id}`,
      method: 'DELETE',
      success: () => {
        Swal.fire('Deleted', 'Supplier berhasil dihapus', 'success');
        loadSuppliers();
      }
    });
  });
});
