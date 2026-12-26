// The page remembers the last responses of the server, so that it can show a version that
// the user saw before at once.
const maxResponses = 32;
const maxLength = 100_000_000;

// createResponses remembers the responses to requests. request sends the JSON of a request
// to the server and returns the promise of the response. Its second argument is a signal
// that cancels the request.
//
// get returns the promise of a response, and forget drops a response that is no longer
// valid.
export function createResponses(request) {
  // The map holds the response that nobody used for the longest time first.
  const responses = new Map();
  const lengthOf = body => (body.svg?.length ?? 0) + (body.light?.length ?? 0) + (body.image?.length ?? 0);

  return {
    async get(json, signal) {
      const body = responses.get(json) ?? await request(json, signal);
      responses.delete(json);
      responses.set(json, body);
      let total = [...responses.values()].reduce((sum, response) => sum + lengthOf(response), 0);
      for (const [key, response] of responses) {
        if (key === json || (responses.size <= maxResponses && total <= maxLength)) break;
        total -= lengthOf(response);
        responses.delete(key);
      }
      return body;
    },
    forget: json => { responses.delete(json); }
  };
}
