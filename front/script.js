
function addField() {
  const fieldsDiv = document.getElementById('fields');
  const newField = document.createElement('div');
  newField.className = 'field-data'
  newField.innerHTML =`
    <input name="names"  placeholder="Field name" />
    <input type="number" min="0" name="offsets" placeholder="Field offset" required />
    <input type="number" min="0" name="sizes" placeholder="Field size" required />
    <input type="number" min="0" name="values" placeholder="Field value" required />
    <button type="button" class="remove-btn">X</button>
  `;

  const removeButton = newField.querySelector('.remove-btn');
  removeButton.addEventListener('click', function () {
    this.parentElement.remove();
  });
  
  fieldsDiv.appendChild(newField);
}

document.getElementById('Bit-Fields').addEventListener('submit', async function (e) {
  e.preventDefault();
  const formData = new FormData(e.target);

  const names = formData.getAll('names');
  const offsets = formData.getAll('offsets');
  const sizes = formData.getAll('sizes');
  const values = formData.getAll('values');

  const MAX_SIZE = 64;

  let total_size = sizes.reduce((partial_sum, a) => partial_sum + Number(a), 0);

  if (MAX_SIZE < total_size) {
    alert("total size: " + total_size + " Exiding max size: " + MAX_SIZE);
    return;
  }

  const fields = names.map((_, i) => ({
    name: names[i],
    offset: Number(offsets[i]),
    size: Number(sizes[i]),
    value: Number(values[i])
  }));

  const ip = formData.get('ip');
  const port = formData.get('port');
  const reg_address = formData.get('reg_address');
  const vec_size = Number(document.querySelector('input[name="size"]:checked').value);

  const msg = {dest: ip + ":" + port, reg_address, vec_size, fields}

  console.log(msg);
  
  try {
    const response = await fetch('/submit', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(msg)
    });

    const result = await response.text();
    alert(result);
  } catch (error) {
    alert("Error sending data");
    console.error(error);
  }
});
