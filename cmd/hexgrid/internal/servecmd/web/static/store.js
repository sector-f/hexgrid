// The staged versions of all pages are in a database of the browser. Unlike the local
// storage, it has room for large drawings.
const storeName = 'versions';
let opened = null;

function open() {
  opened ??= new Promise((resolve, reject) => {
    const request = indexedDB.open('hexgrid', 1);
    request.onupgradeneeded = () => request.result.createObjectStore(storeName, { keyPath: 'id' }).createIndex('page', 'page');
    request.onsuccess = () => {
      // Another tab, or a newer page, can wait until this one closes the database.
      request.result.onversionchange = () => {
        request.result.close();
        opened = null;
      };
      resolve(request.result);
    };
    request.onerror = () => reject(request.error);
  });
  return opened;
}

// run calls work with the store and returns the promise of the result of the request that
// work makes.
async function run(mode, work) {
  const database = await open();
  return new Promise((resolve, reject) => {
    const transaction = database.transaction(storeName, mode);
    const request = work(transaction.objectStore(storeName));
    transaction.oncomplete = () => resolve(request.result);
    transaction.onabort = () => reject(transaction.error);
  });
}

// loadVersions returns the versions of a page, oldest first. The promises of all three
// functions fail if the browser blocks the database.
export async function loadVersions(page) {
  const versions = await run('readonly', store => store.index('page').getAll(page));
  return versions.sort((a, b) => a.number - b.number);
}

export const saveVersion = version => run('readwrite', store => store.put(version));
export const deleteVersion = version => run('readwrite', store => store.delete(version.id));
