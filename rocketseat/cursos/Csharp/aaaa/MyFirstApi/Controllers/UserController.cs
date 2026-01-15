using Microsoft.AspNetCore.Http;
using Microsoft.AspNetCore.Mvc;

namespace MyFirstApi.Controllers
{
    [Route("api/[controller]")]
    [ApiController]
    public class UserController : ControllerBase
    {
        [HttpGet]
        [ProducesResponseType(StatusCodes.Status204NoContent)]
        public IActionResult Get(string name)
        {
            var response = new Response
            {
                Age = 7,
                Name = "Tonho"
            };

            return NoContent();
        }
    }
}
